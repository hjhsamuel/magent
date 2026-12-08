package schema

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const SessionCollection = "magent_session"

type Session struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	Name      string        `bson:"name"`
	User      int           `bson:"user"`
	Status    SessionState  `bson:"status"`
	RunId     string        `bson:"run_id"` // 映射到 runtime 的真实 id
	Seq       uint64        `bson:"seq"`    // turn index
	CreatedAt time.Time     `bson:"created_at"`
	UpdatedAt time.Time     `bson:"updated_at"`
}

type SessionState int

const (
	SessionStateInit      SessionState = iota // 初始状态
	SessionStateRunning                       // 运行中
	SessionStateCompleted                     // 运行结束
	SessionStateDeleted                       // 已删除
	SessionStateArchived                      // 已归档
)

type SessionType int

const (
	SessionTypeChat    SessionType = iota // chat
	SessionTypeCronJob                    // cronjob
)
