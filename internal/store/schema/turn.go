package schema

import (
	"encoding/json"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const TurnCollection = "magent_turn"

type Turn struct {
	ID        bson.ObjectID `bson:"_id,omitempty"`
	Session   bson.ObjectID `bson:"session"`
	Index     uint64        `bson:"index"`
	TurnID    string        `bson:"turn_id"` // 映射到 runtime 的真实 turn id
	CreatedAt time.Time     `bson:"created_at"`
	Messages  []*Message    `bson:"messages"`
}

type Message struct {
	Role      MessageRole `bson:"role"`
	Content   string      `bson:"content"`
	McpApp    *McpApp     `bson:"mcp_app"`
	CreatedAt time.Time   `bson:"created_at"`
	Disable   bool        `bson:"disable"`
}

type McpApp struct {
	ID        string          `bson:"id"`
	Server    string          `bson:"server"`
	Tool      string          `bson:"tool"`
	Uri       string          `bson:"uri"`
	Arguments json.RawMessage `bson:"arguments"`
	Result    json.RawMessage `bson:"result"`
	Mode      string          `bson:"mode"`
}

type MessageRole string

const (
	MessageRoleUser       MessageRole = "user"        // 用户普通输入
	MessageRoleModel      MessageRole = "model"       // 模型输出
	MessageRoleUserInput  MessageRole = "user-input"  // 用户审批
	MessageRoleModelError MessageRole = "model-error" // 模型输出的错误信息
	MessageRoleMcpApp     MessageRole = "mcp-app"     // mcp app
)
