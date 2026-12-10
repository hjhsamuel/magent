package entities

import "encoding/json"

type StreamReq struct {
	ID  string `form:"id"`  // 会话 id
	Seq uint64 `form:"seq"` // sse chunk id
}

type ChatReq struct {
	ID      string `uri:"id" swaggerignore:"true"` // 会话 id
	Content string `json:"content"`                // 消息
}

type ApprovalReq struct {
	ID     string       `uri:"id" swaggerignore:"true"` // 会话 id
	Accept bool         `json:"accept"`                 // 审批结果
	Info   ApprovalInfo `json:"info"`                   // 审批内容
}

type ApprovalInfo struct {
	ID     json.RawMessage `json:"id" swaggertype:"string"`     // 审批 id
	Method string          `json:"method"`                      // 具体审批类型
	Params json.RawMessage `json:"params" swaggertype:"object"` // 审批响应。权限：回传；mcp：JsonSchema 响应结果
}

type CancelReq struct {
	ID string `uri:"id" swaggerignore:"true"` // 会话 id
}

type ReadMcpResourceReq struct {
	ID     string `uri:"id" swaggerignore:"true"` // 会话 id
	Server string `json:"server"`                 // server
	URI    string `json:"uri"`                    // uri
	CallID string `json:"call_id"`                // mcp_app 事件中的工具调用 ID
}

type ReadMcpResourceRsp struct {
	ID        string         `json:"id"`
	Resources []*McpResource `json:"resources"`
}

type McpResource struct {
	URI      string          `json:"uri"`                                 // uri
	MimeType *string         `json:"mime_type,omitempty"`                 // 类型
	Text     *string         `json:"text,omitempty"`                      // html
	Blob     *string         `json:"blob,omitempty"`                      // base64 编码 html
	Meta     json.RawMessage `json:"meta,omitempty" swaggertype:"object"` // 渲染配置
}

type McpToolCallReq struct {
	ID        string          `uri:"id" swaggerignore:"true"` // 会话 id
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments,omitempty" swaggertype:"object"`
	Meta      json.RawMessage `json:"_meta,omitempty" swaggertype:"object"`
}

type McpToolCallRsp struct {
	Content           []json.RawMessage `json:"content" swaggertype:"array,object"`
	StructuredContent json.RawMessage   `json:"structuredContent,omitempty" swaggertype:"object"`
	IsError           *bool             `json:"isError,omitempty"`
	Meta              json.RawMessage   `json:"_meta,omitempty" swaggertype:"object"`
}

type AppendModelContextReq struct {
	ID                string            `uri:"id" swaggerignore:"true"`                  // 会话 id
	TurnID            string            `uri:"turn_id" swaggerignore:"true"`             // 轮次 id
	CallID            string            `json:"call_id" validate:"required"`             // mcp apps 工具调用 id。在上下文添加成功后，会将表单置为不可用
	Content           []json.RawMessage `json:"content" swaggertype:"array,object"`      // 上下文信息（目前仅支持文本类型）
	StructuredContent json.RawMessage   `json:"structured_content" swaggertype:"object"` // 结构化上下文信息
}

type GetSessionListReq struct {
	Offset string `form:"offset"` // 检索游标
	Limit  int64  `form:"limit"`  // 检索数量
}

type GetSessionListRsp struct {
	Offset string         `json:"offset"` // 继续检索游标
	Data   []*SessionBase `json:"data"`
}

type SessionBase struct {
	ID        string `json:"id"`         // 会话 id
	Name      string `json:"name"`       // 标题
	Status    int    `json:"status"`     // 状态。0：新建；1：运行中；2：已完成
	CreatedAt int64  `json:"created_at"` // 创建时间
	UpdatedAt int64  `json:"updated_at"` // 更新时间
}

type GetTurnsReq struct {
	ID     string `uri:"id" swaggerignore:"true"` // 会话 id
	Offset string `form:"offset"`                 // 检索游标
	Limit  int64  `form:"limit"`                  // 检索数量
}

type GetTurnsRsp struct {
	Offset string      `json:"offset"` // 继续检索游标
	Data   []*TurnBase `json:"data"`
}

type TurnBase struct {
	ID       string     `json:"id"` // 轮次 id
	Messages []*Message `json:"messages"`
}

type Message struct {
	Role      string  `json:"role"`              // 角色
	Content   string  `json:"content"`           // 消息
	McpApp    *McpApp `json:"mcp_app,omitempty"` // mcp app
	CreatedAt int64   `json:"created_at"`        // 创建时间
	Disable   bool    `json:"disable"`           // 该消息是否可用（仅用于 mcp apps ui）
}

type McpApp struct {
	ID        string          `json:"id"`
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Uri       string          `json:"uri"`
	Arguments json.RawMessage `json:"arguments" swaggertype:"object"`
	Result    json.RawMessage `json:"result" swaggertype:"object"`
	Mode      string          `json:"mode"`
}

type DelSessionReq struct {
	ID string `uri:"id"` // 会话 id
}

type GetTurnItemsReq struct {
	ID     string `uri:"id" swaggerignore:"true"`      // 会话 id
	TurnID string `uri:"turn_id" swaggerignore:"true"` // 轮次 id
}
