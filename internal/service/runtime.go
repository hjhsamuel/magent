package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-contrib/sse"
	"github.com/gin-gonic/gin"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/hjhsamuel/magent/internal/codex"
	"github.com/hjhsamuel/magent/internal/prompts"
	"github.com/hjhsamuel/magent/internal/ringbuffer"
	"github.com/hjhsamuel/magent/internal/store/schema"
	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (s *Service) Listen(
	c *gin.Context,
	auth *utils.Auth,
	sessionId string,
	seq uint64,
) error {
	ctx := c.Request.Context()

	cs, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return err
	}

	var (
		id    string
		runId string
	)
	if sessionId == "" {
		r, err := cs.NewRuntime(context.Background(), codex.ThreadStartParams{})
		if err != nil {
			return err
		}
		runId = r.ThreadID()

		sid, err := s.store.CreateSession(ctx, &schema.Session{
			Name:      "New Chat",
			User:      auth.ID,
			Status:    schema.SessionStateInit,
			RunId:     runId,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
		if err != nil {
			_ = r.Close()
			return err
		}
		id = sid.Hex()
	} else {
		sid, err := bson.ObjectIDFromHex(sessionId)
		if err != nil {
			return err
		}
		obj, err := s.store.GetSession(
			ctx,
			bson.M{
				"_id":  sid,
				"user": auth.ID,
				"status": bson.M{
					"$in": []schema.SessionState{
						schema.SessionStateInit,
						schema.SessionStateRunning,
						schema.SessionStateCompleted,
					},
				},
			},
		)
		if err != nil {
			return err
		}
		runId, id = obj.RunId, sessionId
	}

	buffer, err := s.rb.CreateOrGet(runId)
	if err != nil {
		return err
	}
	consumer, err := buffer.ConnectConsumer(seq)
	if err != nil {
		// 仅当为新会话时关闭 ringbuffer
		if sessionId == "" {
			buffer.Close()
		}
		return err
	}
	defer consumer.Close()

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	// 补偿：可能因断连导致的审批请求未送达
	if r := cs.GetRuntime(runId); r != nil {
		approveReqs := r.ApprovalRequests()
		if len(approveReqs) != 0 {
			for _, req := range approveReqs {
				event, _, err := parseRuntimeMessage(req)
				if err != nil {
					continue
				}
				_ = s.pushSSEvent(c, *event)
			}
		}
	}

	if err = s.pushSSEvent(c, ringbuffer.Payload{
		Type: ringbuffer.SSEventInit,
		Data: ringbuffer.CommonEvent{Data: id},
	}); err != nil {
		return err
	}

	events, err := consumer.ReadAll()
	if err != nil {
		return err
	}
	if err = s.pushSSEvent(c, events...); err != nil {
		return err
	}

	for {
		item, err := consumer.Next(ctx)
		if err != nil {
			if errors.Is(err, ctx.Err()) || errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}
		if err = s.pushSSEvent(c, item); err != nil {
			return err
		}
	}
}

func (s *Service) pushSSEvent(ctx *gin.Context, events ...ringbuffer.Payload) error {
	if len(events) == 0 {
		return nil
	}

	for _, event := range events {
		select {
		case <-ctx.Request.Context().Done():
			return ctx.Err()
		default:
			ctx.Render(-1, sse.Event{
				Event: string(event.Type),
				Id:    strconv.FormatUint(event.ID, 10),
				Data:  event.Data,
			})
		}
	}
	ctx.Writer.Flush()

	return nil
}

func (s *Service) Chat(
	auth *utils.Auth,
	sessionId string,
	content string,
) error {
	sid, err := bson.ObjectIDFromHex(sessionId)
	if err != nil {
		return err
	}
	obj, err := s.store.GetSession(
		context.Background(),
		bson.M{
			"_id":    sid,
			"user":   auth.ID,
			"status": bson.M{"$in": []schema.SessionState{schema.SessionStateInit, schema.SessionStateCompleted}},
		},
	)
	if err != nil {
		return err
	}
	if obj.RunId == "" {
		return errors.New("invalid session")
	}

	buffer, err := s.rb.CreateOrGet(obj.RunId)
	if err != nil {
		return err
	}
	producer, err := buffer.ConnectProducer()
	if err != nil {
		return err
	}

	cs := s.cm.Get(auth.ID)
	if cs == nil {
		producer.Close()
		return errors.New("open sse connection first")
	}
	r, err := cs.ResumeRuntime(context.Background(), obj.RunId)
	if err != nil {
		producer.Close()
		return err
	}

	turnId, index, err := s.store.StartTurn(context.Background(), sid, content)
	if err != nil {
		_ = r.Close()
		producer.Close()
		return err
	}

	go s.turnStart(sid, index, r, producer, content)

	response, err := r.TurnStart(context.Background(), codex.TurnStartParams{
		ThreadID: r.ThreadID(),
		Input:    []codex.TextInput{{Type: "text", Text: content}},
	})
	if err != nil {
		_ = r.Close()
		producer.Close()
		_ = s.store.TurnComplete(
			context.Background(),
			obj.RunId,
			bson.M{"_id": turnId},
			&schema.Message{
				Role:      schema.MessageRoleModel,
				Content:   err.Error(),
				CreatedAt: time.Now(),
			},
		)
		return err
	}

	_ = s.store.UpdateTurn(
		context.Background(),
		bson.M{"_id": turnId},
		bson.M{"$set": bson.M{"turn_id": response.Turn.ID}},
	)

	return nil
}

func (s *Service) turnStart(
	sessionId bson.ObjectID,
	turnIndex uint64,
	r *codex.Runtime,
	producer *ringbuffer.Producer,
	content string,
) {
	defer producer.Close()
	defer r.Close()

	wg := &sync.WaitGroup{}
	itemEvents := make(chan *schema.Message, 100)

	if turnIndex == 0 && content != "" {
		wg.Add(1)
		go s.generateSessionTitle(wg, sessionId, content, producer)
	}

	wg.Add(1)
	go s.appendItemEvents(wg, sessionId, turnIndex, itemEvents)

	done, message := s.solveRuntimeEvents(r, producer, itemEvents)

	// 执行结束，关闭 channel，等待 goroutine 退出
	close(itemEvents)
	// 确保标题生成结束
	wg.Wait()

	if done {
		_ = s.store.TurnComplete(
			context.Background(),
			r.ThreadID(),
			bson.M{"session": sessionId, "index": turnIndex},
			message,
		)
		_, _ = producer.Write(ringbuffer.Payload{
			Type: ringbuffer.SSEventComplete,
			Data: message.Content,
		})
	}
}

func (s *Service) appendItemEvents(
	wg *sync.WaitGroup,
	sid bson.ObjectID,
	index uint64,
	ch chan *schema.Message,
) {
	defer wg.Done()

	for message := range ch {
		_ = s.store.UpdateTurn(
			context.Background(),
			bson.M{"session": sid, "index": index},
			bson.M{"$push": bson.M{"messages": message}},
		)
	}
}

func (s *Service) solveRuntimeEvents(
	r *codex.Runtime,
	producer *ringbuffer.Producer,
	itemEvents chan *schema.Message,
) (bool, *schema.Message) {
	for {
		select {
		case e := <-r.Events():
			payload, completed, err := parseRuntimeMessage(e)
			if err != nil {
				if e.Method != codex.MethodTurnCompleted {
					continue
				}
				completed = &completedTurn{Error: err.Error()}
			}
			if payload != nil {
				_, _ = producer.Write(*payload)
				// 如果是 mcp_app 信号，补充一个 part_end
				if payload.Type == ringbuffer.SSEventMcpApp {
					// 尝试将 mcp app 消息异步写入数据库
					if v, ok := payload.Data.(ringbuffer.McpAppEvent); ok {
						message := &schema.Message{
							Role: schema.MessageRoleMcpApp,
							McpApp: &schema.McpApp{
								ID:        v.ID,
								Server:    v.Server,
								Tool:      v.Tool,
								Uri:       v.Uri,
								Arguments: v.Arguments,
								Result:    v.Result,
								Mode:      v.Mode,
							},
							CreatedAt: time.Now(),
						}
						// 非阻塞传递，允许数据被丢弃
						select {
						case itemEvents <- message:
						default:

						}
					}
					_, _ = producer.Write(ringbuffer.Payload{Type: ringbuffer.SSEventPartEnd})
				}
			}
			if completed == nil {
				continue
			}

			var message *schema.Message
			if completed.Summary != "" {
				message = &schema.Message{
					Role:      schema.MessageRoleModel,
					Content:   completed.Summary,
					CreatedAt: time.Now(),
				}
			} else {
				message = &schema.Message{
					Role:      schema.MessageRoleModelError,
					Content:   completed.Error,
					CreatedAt: time.Now(),
				}
			}

			return true, message
		case <-r.Done():
			return false, nil
		}
	}
}

func (s *Service) generateSessionTitle(
	wg *sync.WaitGroup,
	sid bson.ObjectID,
	content string,
	producer *ringbuffer.Producer,
) {
	defer wg.Done()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	title, err := s.topic.Complete(ctx, "", prompts.TopicPrompt, content)
	if err != nil {
		logrus.WithError(err).Warn("generate session title")
		if len(content) > 40 {
			title = content[:36] + "..."
		} else {
			title = content
		}
	}
	err = s.store.UpdateSession(
		context.Background(),
		bson.M{"_id": sid},
		bson.M{"$set": bson.M{"name": title}},
	)
	_, _ = producer.Write(ringbuffer.Payload{
		Type: ringbuffer.SSEventTitle,
		Data: ringbuffer.CommonEvent{Data: title},
	})
	if err != nil {
		logrus.WithError(err).WithField("session", sid.Hex()).Warn("could not generate session title")
	}
}

func (s *Service) Approve(
	auth *utils.Auth,
	sessionId string,
	id json.RawMessage,
	accept bool,
	method string,
	result json.RawMessage,
) error {
	var decision codex.ApprovalDecision
	if accept {
		decision = codex.ApprovalAccept
	} else {
		decision = codex.ApprovalDecline
	}

	sid, err := bson.ObjectIDFromHex(sessionId)
	if err != nil {
		return err
	}
	obj, err := s.store.GetSession(
		context.Background(),
		bson.M{
			"_id":    sid,
			"user":   auth.ID,
			"status": schema.SessionStateRunning,
		},
	)
	if err != nil {
		return err
	}

	server := s.cm.Get(obj.User)
	if server == nil {
		return errors.New("runtime not found")
	}
	r := server.GetRuntime(obj.RunId)
	if r == nil {
		return errors.New("runtime not found")
	}
	switch codex.Method(method) {
	case codex.MethodCommandExecutionApproval, codex.MethodFileChangeApproval:
		return r.Approve(context.Background(), id, decision)
	case codex.MethodPermissionsApproval:
		var permission codex.GrantedPermissionProfile
		if decision == codex.ApprovalAccept {
			if err = json.Unmarshal(result, &permission); err != nil {
				return err
			}
		}
		return r.ApprovePermissions(context.Background(), id, decision, permission)
	case codex.MethodMcpServerElicitation:
		return r.RespondElicitation(context.Background(), id, decision, result)
	default:
		return errors.New("unknown method")
	}
}

func (s *Service) ReadMcpResource(
	auth *utils.Auth,
	id string,
	callID string,
	server string,
	uri string,
) (*codex.McpResourceReadResponse, error) {
	sid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	obj, err := s.store.GetSession(
		context.Background(),
		bson.M{
			"_id":  sid,
			"user": auth.ID,
			"status": bson.M{"$in": []schema.SessionState{
				schema.SessionStateInit,
				schema.SessionStateRunning,
				schema.SessionStateCompleted,
			}},
		},
	)
	if err != nil {
		return nil, err
	}
	if obj.RunId == "" {
		return nil, errors.New("resource not found")
	}
	ur, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return ur.ReadMcpResource(ctx, obj.RunId, callID, server, uri)
}

func (s *Service) McpToolCall(
	auth *utils.Auth,
	id string,
	params *codex.McpServerToolCallParams,
) (*codex.McpServerToolCallResponse, error) {
	sid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}
	obj, err := s.store.GetSession(
		context.Background(),
		bson.M{
			"_id":  sid,
			"user": auth.ID,
			"status": bson.M{"$in": []schema.SessionState{
				schema.SessionStateInit,
				schema.SessionStateRunning,
				schema.SessionStateCompleted,
			}},
		},
	)
	if err != nil {
		return nil, err
	}
	if obj.RunId == "" {
		return nil, errors.New("resource not found")
	}
	ur, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return nil, err
	}
	params.ThreadID = obj.RunId

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return ur.McpToolCall(ctx, params)
}

func (s *Service) getWebsocketHeaders() http.Header {
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer "+s.wsToken)
	return headers
}

func (s *Service) Cancel(auth *utils.Auth, sessionId string) error {
	sid, err := bson.ObjectIDFromHex(sessionId)
	if err != nil {
		return err
	}
	session, err := s.store.GetSession(
		context.Background(),
		bson.M{
			"_id":    sid,
			"user":   auth.ID,
			"status": schema.SessionStateRunning,
		},
	)
	if err != nil {
		return err
	}
	if session.Seq == 0 {
		return errors.New("no active turn")
	}
	server, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return errors.New("runtime not found")
	}
	r := server.GetRuntime(session.RunId)
	if r == nil {
		return errors.New("runtime not found")
	}

	// StartTurn uses the session sequence before incrementing it as the turn index.
	turns, err := s.store.GetTurnList(
		context.Background(),
		bson.M{"session": sid, "index": bson.M{"$lt": session.Seq}},
		options.Find().SetSort(bson.M{"_id": -1}).SetLimit(1),
	)
	if err != nil {
		return err
	}
	if len(turns) != 1 || turns[0].TurnID == "" {
		return errors.New("active turn ID unavailable")
	}
	return r.TurnInterrupt(context.Background(), codex.TurnInterruptParams{
		ThreadID: session.RunId,
		TurnID:   turns[0].TurnID,
	})
}

func (s *Service) AppendModelContextFromMcp(
	auth *utils.Auth,
	id string,
	turnId string,
	callId string,
	content []json.RawMessage,
	structuredContent json.RawMessage,
) error {
	sid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}
	tid, err := bson.ObjectIDFromHex(turnId)
	if err != nil {
		return err
	}

	// 只允许向轮次结束的会话添加内容
	sObj, err := s.store.GetSession(
		context.Background(),
		bson.M{"_id": sid, "status": schema.SessionStateCompleted},
	)
	if err != nil {
		return err
	}

	// 构造消息
	contents := make([]any, 0)
	for _, elem := range content {
		var info map[string]any
		if err = json.Unmarshal(elem, &info); err != nil {
			logrus.WithError(err).WithField("content", string(elem)).Warn("parse inject content")
			continue
		}

		vt, ok := info["type"].(string)
		if !ok {
			continue
		}
		// 暂时仅支持 text
		switch vt {
		case "text":
			if v, vok := info["text"].(string); vok {
				contents = append(contents, map[string]string{
					"type": "input_text",
					"text": v,
				})
			}
		case "image":
			continue
		case "audio":
			continue
		case "tool_use":
			continue
		case "tool_result":
			continue
		default:
			continue
		}
	}
	if len(structuredContent) != 0 {
		contents = append(contents, map[string]string{
			"type": "input_text",
			"text": string(structuredContent),
		})
	}
	items := []any{
		map[string]any{
			"type":    "message",
			"role":    "user",
			"content": contents,
		},
	}

	ur, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return err
	}

	// 先更新消息
	if err = s.store.UpdateTurn(
		context.Background(),
		bson.M{
			"_id":     tid,
			"session": sid,
			"messages": bson.M{
				"$elemMatch": bson.M{
					"mcp_app.id": callId,
					"$or": bson.A{
						bson.M{"disable": false},
						bson.M{"disable": bson.M{"$exists": false}},
					},
				},
			},
		},
		bson.M{"$set": bson.M{"messages.$.disable": true}},
	); err != nil {
		return err
	}

	if err = ur.ThreadInjectItems(context.Background(), sObj.RunId, items); err != nil {
		// 消息发送失败，需要将记录还原
		_ = s.store.UpdateTurn(
			context.Background(),
			bson.M{"_id": tid, "messages.mcp_app.id": callId},
			bson.M{"$set": bson.M{"messages.$.disable": false}},
		)
		return err
	}

	return nil
}
