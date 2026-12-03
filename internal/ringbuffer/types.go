package ringbuffer

import (
	"encoding/json"
	"errors"
	"time"
)

const (
	Capacity        = 1024
	MaxIdleDuration = 10 * time.Second
)

var (
	ErrClosed            = errors.New("sse: closed")
	ErrProducerConnected = errors.New("sse: producer already connected")
	ErrConsumerConnected = errors.New("sse: consumer already connected")
	ErrExists            = errors.New("sse: stream already exists")
)

type Payload struct {
	ID   uint64
	Type SSEvent
	Data any
}

type SSEvent string

const (
	SSEventInit           SSEvent = "init"            // 完成初始化
	SSEventTitle          SSEvent = "title"           // 标题
	SSEventPartEnd        SSEvent = "part_end"        // 中间段落结束
	SSEventMcpApp         SSEvent = "mcp_app"         // MCP 应用资源
	SSEventReasoningDelta SSEvent = "reasoning_delta" // 思考片段
	SSEventReasoning      SSEvent = "reasoning"       // 思考内容
	SSEventMessageDelta   SSEvent = "message_delta"   // 正文片段
	SSEventMessage        SSEvent = "message"         // 正文内容
	SSEventComplete       SSEvent = "complete"        // 对话结束
	SSEventApprove        SSEvent = "approve"         // 审批请求
	SSEventError          SSEvent = "error"           // 错误信息
	SSEventUserMessage    SSEvent = "user_message"    // 用户输入消息
	SSEventCommandExec    SSEvent = "cmd_exec"        // 命令执行
)

// CommonEvent 将普通的数据进行结构体封装，避免浏览器将 sse 数据的第一个空格移除
type CommonEvent struct {
	Data string `json:"data"`
}

type ApproveReq struct {
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Content string          `json:"content"`
}

type PermissionReq struct {
	ID         json.RawMessage `json:"id"`
	Method     string          `json:"method"`
	Content    string          `json:"content"`
	Permission any             `json:"permission"`
}

type ElicitationReq struct {
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Content string          `json:"content"`
	Schema  json.RawMessage `json:"schema"`
}

type ErrorEvent struct {
	Message           string `json:"message"`
	AdditionalDetails string `json:"additional_details"`
}

type McpAppEvent struct {
	Tool      string          `json:"tool,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	ID        string          `json:"id"`
	Server    string          `json:"server"`
	Uri       string          `json:"uri"`
	Arguments json.RawMessage `json:"arguments"`
	Mode      string          `json:"mode,omitempty"`
}

type PlanEvent struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

type CmdExecEvent struct {
	Cwd     string `json:"cwd"`
	Content string `json:"content"`
}
