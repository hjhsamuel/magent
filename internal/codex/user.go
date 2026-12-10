package codex

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sync"
)

// UserRuntime owns one user's active runtimes, keyed by thread ID.
type UserRuntime struct {
	endpoint string
	headers  http.Header
	mu       sync.Mutex
	closed   bool
	done     chan struct{}
	runtimes map[string]*Runtime
}

func (s *UserRuntime) Wait() {
	<-s.done
}

func (s *UserRuntime) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.closed = true
	for id, r := range s.runtimes {
		_ = r.Close()
		delete(s.runtimes, id)
	}
	close(s.done)
}

func (s *UserRuntime) connect(ctx context.Context) (*Runtime, error) {
	if s.closed {
		return nil, errors.New("server closed")
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	return NewRuntimeContext(ctx, s.endpoint, s.headers)
}

// GetRuntime returns the active connection for threadID, or nil if unavailable.
func (s *UserRuntime) GetRuntime(threadID string) *Runtime {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.activeRuntimeLocked(threadID)
}

// activeRuntimeLocked is called with mu held.
func (s *UserRuntime) activeRuntimeLocked(threadID string) *Runtime {
	r := s.runtimes[threadID]
	if r != nil {
		select {
		case <-r.Done():
			delete(s.runtimes, threadID)
			return nil
		default:
		}
	}
	return r
}

func (s *UserRuntime) NewRuntime(ctx context.Context, params ThreadStartParams) (*Runtime, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, errors.New("server closed")
	}

	r, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}

	rsp, err := r.ThreadStart(ctx, params)
	if err != nil {
		_ = r.Close()
		return nil, err
	}
	threadID := rsp.Thread.ID
	s.runtimes[threadID] = r

	go func() {
		r.WaitClosed()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.runtimes[threadID] == r {
			delete(s.runtimes, threadID)
		}
	}()

	return r, nil
}

func (s *UserRuntime) ResumeRuntime(ctx context.Context, threadID string) (*Runtime, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, errors.New("server closed")
	}

	if r := s.activeRuntimeLocked(threadID); r != nil {
		return r, nil
	}

	r, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	_, err = r.ThreadResume(ctx, ThreadResumeParams{
		ThreadID:     threadID,
		ExcludeTurns: true,
	})
	if err != nil {
		_ = r.Close()
		return nil, err
	}
	s.runtimes[threadID] = r

	go func() {
		r.WaitClosed()
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.runtimes[threadID] == r {
			delete(s.runtimes, threadID)
		}
	}()

	return r, nil
}

// RemoveRuntime closes and removes an active connection without deleting the
// persisted thread. Missing entries are a no-op. Keep the lock until Close
// finishes so concurrent opens cannot replace a connection still shutting down.
func (s *UserRuntime) RemoveRuntime(threadID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.runtimes[threadID]
	if r == nil {
		return nil
	}
	if err := r.Close(); err != nil {
		return err
	}
	delete(s.runtimes, threadID)
	return nil
}

// ThreadStatuses uses one temporary connection and never resumes the threads.
// On failure the returned map contains only successfully queried statuses.
func (s *UserRuntime) ThreadStatuses(ctx context.Context, threadIDs ...string) (map[string]ThreadStatus, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	statuses := make(map[string]ThreadStatus, len(threadIDs))
	if len(threadIDs) == 0 {
		return statuses, nil
	}
	r, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	go func() {
		for range r.Events() {
		}
	}()
	for _, id := range threadIDs {
		if _, ok := statuses[id]; ok {
			continue
		}

		response, err := r.ThreadRead(ctx, ThreadReadParams{ThreadID: id})
		if err != nil {
			return statuses, fmt.Errorf("read thread %q: %w", id, err)
		}
		statuses[id] = response.Thread.Status
	}
	return statuses, nil
}

// ThreadTurns requests the latest limit turns once per distinct thread over one temporary connection.
// On failure it returns the results for previously completed threads.
func (s *UserRuntime) ThreadTurns(ctx context.Context, limit int, threadIDs ...string) (map[string][]Turn, error) {
	results := make(map[string][]Turn, len(threadIDs))
	if len(threadIDs) == 0 {
		return results, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	go func() {
		for range r.Events() {
		}
	}()

	for _, id := range threadIDs {
		if _, ok := results[id]; ok {
			continue
		}
		params := ThreadTurnsListParams{
			ThreadID:      id,
			SortDirection: "desc",
			ItemsView:     "summary",
			Limit:         limit,
		}
		var response ThreadTurnsListResponse
		if err := r.call(ctx, MethodThreadTurnsList, params, &response); err != nil {
			return results, fmt.Errorf("list turns for thread %q: %w", id, err)
		}
		if response.Data == nil {
			return results, fmt.Errorf("list turns for thread %q: missing data", id)
		}
		results[id] = response.Data
	}
	return results, nil
}

// ThreadInjectItems appends raw Responses API items to the thread's model-visible
// history in order, without starting a turn.
func (s *UserRuntime) ThreadInjectItems(ctx context.Context, threadID string, items []any) error {
	if threadID == "" || len(items) == 0 {
		return errors.New("thread ID and at least one item are required")
	}
	params := map[string]any{"threadId": threadID, "items": items}
	if err := s.callTemporary(ctx, threadID, MethodThreadInjectItems, params, nil); err != nil {
		return fmt.Errorf("inject items into thread %q: %w", threadID, err)
	}
	return nil
}

// ThreadItems returns all items of one turn in execution order.
func (s *UserRuntime) ThreadItems(
	ctx context.Context,
	threadID string,
	turnID string,
	yield func(items []*ItemEntry) error,
) error {
	if threadID == "" || turnID == "" {
		return errors.New("thread ID and turn ID are required")
	}
	s.mu.Lock()
	r, err := s.connect(ctx)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	defer r.Close()
	go func() {
		for range r.Events() {
		}
	}()

	params := map[string]any{
		"threadId":      threadID,
		"turnId":        turnID,
		"sortDirection": "asc",
		"limit":         20,
	}
	seen := make(map[string]struct{})
	for {
		var page ItemsList
		if err = r.call(ctx, MethodThreadItemsList, params, &page); err != nil {
			return fmt.Errorf("list items for thread %q turn %q: %w", threadID, turnID, err)
		}
		if page.Data == nil {
			return fmt.Errorf("list items for thread %q turn %q: missing data", threadID, turnID)
		}

		if err = yield(page.Data); err != nil {
			return err
		}

		if page.NextCursor == "" {
			return nil
		}
		if _, ok := seen[page.NextCursor]; ok {
			return fmt.Errorf("list items for thread %q turn %q: repeated cursor", threadID, turnID)
		}
		seen[page.NextCursor] = struct{}{}
		params["cursor"] = page.NextCursor
	}
}

// DeleteThreads deletes each distinct thread over one temporary connection.
// It returns successfully deleted IDs in input order, stopping at the first error.
func (s *UserRuntime) DeleteThreads(ctx context.Context, threadIDs ...string) ([]string, error) {
	if len(threadIDs) == 0 {
		return nil, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.connect(ctx)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	go func() {
		for range r.Events() {
		}
	}()

	seen := make(map[string]struct{}, len(threadIDs))
	deleted := make([]string, 0, len(threadIDs))
	for _, id := range threadIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		if err = r.call(ctx, MethodThreadDelete, ThreadDeleteParams{ThreadID: id}, nil); err != nil {
			return deleted, fmt.Errorf("delete thread %q: %w", id, err)
		}
		seen[id] = struct{}{}
		deleted = append(deleted, id)
	}
	return deleted, nil
}

func (s *UserRuntime) callTemporary(ctx context.Context, threadID string, method Method, params, result any) error {
	s.mu.Lock()
	r, err := s.connect(ctx)
	s.mu.Unlock()
	if err != nil {
		return err
	}
	defer r.Close()
	go func() {
		for range r.Events() {
		}
	}()
	if threadID != "" {
		if _, err = r.ThreadResume(ctx, ThreadResumeParams{
			ThreadID:     threadID,
			ExcludeTurns: true,
		}); err != nil {
			return fmt.Errorf("resume thread %q: %w", threadID, err)
		}
	}
	return r.call(ctx, method, params, result)
}

func (s *UserRuntime) ReadMcpResource(ctx context.Context, threadID, callID, server, uri string) (*McpResourceReadResponse, error) {
	params := map[string]string{
		"server": server,
		"uri":    uri,
	}
	if threadID != "" {
		params["threadId"] = threadID
		if callID != "" {
			params["originCallId"] = callID
		}
	}
	var result McpResourceReadResponse
	err := s.callTemporary(
		ctx,
		threadID,
		MethodMcpResourceRead,
		params,
		&result,
	)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (s *UserRuntime) McpToolCall(ctx context.Context, params *McpServerToolCallParams) (*McpServerToolCallResponse, error) {
	var result McpServerToolCallResponse
	if params == nil || params.ThreadID == "" {
		return nil, errors.New("thread ID is required")
	}
	if err := s.callTemporary(ctx, params.ThreadID, MethodMcpToolCall, params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func NewUserRuntime(endpoint string, headers http.Header) (*UserRuntime, error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "ws" && u.Scheme != "wss") || u.Hostname() == "" || u.Fragment != "" || u.User != nil {
		return nil, errors.New("expected a ws:// or wss:// Codex endpoint")
	}
	return &UserRuntime{
		endpoint: endpoint,
		headers:  headers.Clone(),
		done:     make(chan struct{}),
		runtimes: make(map[string]*Runtime),
	}, nil
}
