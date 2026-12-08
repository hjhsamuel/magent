package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gin-contrib/sse"
	"github.com/gin-gonic/gin"
	"github.com/hjhsamuel/magent/api/utils"
	"github.com/hjhsamuel/magent/internal/codex"
	"github.com/hjhsamuel/magent/internal/ringbuffer"
	"github.com/hjhsamuel/magent/internal/store/schema"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func (s *Service) GetSessionList(
	auth *utils.Auth,
	offset string,
	limit int64,
) ([]*schema.Session, error) {
	filter := bson.M{
		"user": auth.ID,
		"status": bson.M{"$in": []schema.SessionState{
			schema.SessionStateInit,
			schema.SessionStateRunning,
			schema.SessionStateCompleted,
		}},
	}
	if offset != "" {
		id, err := bson.ObjectIDFromHex(offset)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$gt": id}
	}

	return s.store.FindSession(
		context.Background(),
		filter,
		options.Find().SetSort(bson.M{"_id": -1}).SetLimit(limit),
	)
}

func (s *Service) GetTurns(
	auth *utils.Auth,
	sessionId string,
	offset string,
	limit int64,
) ([]*schema.Turn, error) {
	sid, err := bson.ObjectIDFromHex(sessionId)
	if err != nil {
		return nil, err
	}
	filter := bson.M{"session": sid}

	if offset != "" {
		turnId, err := bson.ObjectIDFromHex(offset)
		if err != nil {
			return nil, err
		}
		filter["_id"] = bson.M{"$gt": turnId}
	}

	return s.store.GetTurnList(
		context.Background(),
		filter,
		options.Find().SetSort(bson.M{"_id": -1}).SetLimit(limit),
	)
}

func (s *Service) DeleteSession(auth *utils.Auth, id string) error {
	sid, err := bson.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	obj, err := s.store.FindAndUpdateOneSession(
		context.Background(),
		bson.M{"_id": sid, "user": auth.ID, "status": schema.SessionStateCompleted},
		bson.M{"$set": bson.M{"status": schema.SessionStateDeleted}},
	)
	if err != nil {
		return err
	}

	ur, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// 不关心是否真的删除成功
	_, _ = ur.DeleteThreads(ctx, obj.RunId)
	return nil
}

func (s *Service) GetTurnItems(
	c *gin.Context,
	sessionId string,
	turnId string,
) error {
	sid, err := bson.ObjectIDFromHex(sessionId)
	if err != nil {
		return err
	}
	tid, err := bson.ObjectIDFromHex(turnId)
	if err != nil {
		return err
	}

	sobj, err := s.store.GetSession(context.Background(), bson.M{"_id": sid})
	if err != nil {
		return err
	}

	tobjs, err := s.store.GetTurnList(
		context.Background(),
		bson.M{"_id": tid},
		options.Find().SetProjection(bson.M{"messages": -1}).SetLimit(1),
	)
	if err != nil {
		return err
	}
	if len(tobjs) == 0 {
		return errors.New("turn not found")
	}

	if sobj.Status == schema.SessionStateRunning && sobj.Seq-1 == tobjs[0].Index {
		return errors.New("turn is still running")
	}

	auth, _ := utils.GetAuth(c)
	ur, err := s.cm.CreateOrGet(auth.ID, s.getWebsocketHeaders())
	if err != nil {
		return err
	}

	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Transfer-Encoding", "chunked")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("X-Accel-Buffering", "no")

	return ur.ThreadItems(
		c.Request.Context(),
		sobj.RunId,
		tobjs[0].TurnID,
		func(items []*codex.ItemEntry) error {
			for _, item := range items {
				if item.Item.ThreadItemItf == nil {
					continue
				}
				switch item.Item.ItemType() {
				case codex.UserMessage:
					info := item.Item.ThreadItemItf.(*codex.UserMessageItem)
					if len(info.Content) == 0 {
						continue
					}
					parts := make([]string, 0)
					for _, elem := range info.Content {
						parts = append(parts, elem.Text)
					}
					c.Render(-1, sse.Event{
						Event: string(ringbuffer.SSEventUserMessage),
						Data: ringbuffer.CommonEvent{
							Data: strings.Join(parts, "\n"),
						},
					})
				case codex.AgentMessage:
					info := item.Item.ThreadItemItf.(*codex.AgentMessageItem)
					if info.Text == "" {
						continue
					}
					c.Render(-1, sse.Event{
						Event: string(ringbuffer.SSEventMessage),
						Data: ringbuffer.CommonEvent{
							Data: info.Text,
						},
					})
				case codex.Plan:
					info := item.Item.ThreadItemItf.(*codex.PlanItem)
					if info.Text == "" {
						continue
					}
					c.Render(-1, sse.Event{
						Event: string(ringbuffer.SSEventMessage),
						Data: ringbuffer.PlanEvent{
							ID:   info.ID,
							Text: info.Text,
						},
					})
				case codex.Reasoning:
					info := item.Item.ThreadItemItf.(*codex.ReasoningItem)
					if len(info.Content) == 0 && len(info.Summary) == 0 {
						continue
					}
					if len(info.Summary) != 0 {
						c.Render(-1, sse.Event{
							Event: string(ringbuffer.SSEventReasoning),
							Data: ringbuffer.CommonEvent{
								Data: strings.Join(info.Summary, "\n\n"),
							},
						})
					} else {
						c.Render(-1, sse.Event{
							Event: string(ringbuffer.SSEventReasoning),
							Data: ringbuffer.CommonEvent{
								Data: strings.Join(info.Content, "\n\n"),
							},
						})
					}
				case codex.CommandExecution:
					info := item.Item.ThreadItemItf.(*codex.CommandExecItem)
					if info.Command == "" {
						continue
					}
					c.Render(-1, sse.Event{
						Event: string(ringbuffer.SSEventCommandExec),
						Data: ringbuffer.CmdExecEvent{
							Cwd:     info.Cwd,
							Content: info.Command,
						},
					})
				case codex.McpToolCall:
					info := item.Item.ThreadItemItf.(*codex.McpToolCallItem)
					if info.McpAppResourceURI == "" {
						continue
					}
					var mode string
					if info.McpAppUI != nil {
						mode = string(info.McpAppUI.PreferredModelDisplayMode)
					}
					c.Render(-1, sse.Event{
						Event: string(ringbuffer.SSEventMcpApp),
						Data: ringbuffer.McpAppEvent{
							Tool:      info.Tool,
							Result:    info.Result,
							ID:        info.ID,
							Server:    info.Server,
							Uri:       info.McpAppResourceURI,
							Arguments: info.Arguments,
							Mode:      mode,
						},
					})
				default:
					continue
				}
			}
			c.Writer.Flush()
			return nil
		},
	)
}
