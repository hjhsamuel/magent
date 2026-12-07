package codex

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Model                 string               `toml:"model"`
	ModelProvider         string               `toml:"model_provider"`
	ApprovalPolicy        *ApprovalPolicy      `toml:"approval_policy,omitempty"`
	ApprovalsReviewer     ApprovalReviewerKind `toml:"approvals_reviewer,omitempty"`
	ForcedLoginMethod     ForcedLoginKind      `toml:"forced_login_method"`
	ModelReasoningEffort  ReasoningEffort      `toml:"model_reasoning_effort"`
	WebSearch             WebSearchKind        `toml:"web_search"`
	ShowRawAgentReasoning bool                 `toml:"show_raw_agent_reasoning"`
	ModelCatalogJson      string               `toml:"model_catalog_json"`
	SandBoxMode           SandBoxModeKind      `toml:"sandbox_mode"`
	ModelProviders        map[string]Model     `toml:"model_providers"`
	McpServers            map[string]McpServer `toml:"mcp_servers,omitempty"`
}

type ApprovalReviewerKind string

const (
	ApprovalReviewerKindUser ApprovalReviewerKind = "user"
	ApprovalReviewerKindAuto ApprovalReviewerKind = "auto_review"
)

type ApprovalPolicy struct {
	Name     *string           `toml:"name"`
	Granular *ApprovalGranular `toml:"granular"`
}

func (p *ApprovalPolicy) UnmarshalTOML(value any) error {
	switch v := value.(type) {
	case string:
		*p = ApprovalPolicy{Name: &v}
	case map[string]any:
		raw, err := toml.Marshal(v)
		if err != nil {
			return err
		}

		var obj struct {
			Granular ApprovalGranular `toml:"granular"`
		}
		if err = toml.Unmarshal(raw, &obj); err != nil {
			return err
		}
		*p = ApprovalPolicy{Granular: &obj.Granular}
	default:
		return fmt.Errorf("approval_policy must be a string or a granular table")
	}
	return nil
}

func (p *ApprovalPolicy) MarshalTOML() ([]byte, error) {
	if p.Name == nil && p.Granular == nil {
		return []byte(""), nil
	}

	if p.Name != nil {
		return []byte(quoteTOMLString(*p.Name)), nil
	}

	content, err := toml.Marshal(p.Granular)
	if err != nil {
		return nil, err
	}
	b := bytes.NewBuffer(nil)
	b.Write([]byte("{ granular = { "))
	b.Write(bytes.ReplaceAll(bytes.TrimSpace(content), []byte("\n"), []byte(", ")))
	b.Write([]byte(" } }"))
	return b.Bytes(), nil
}

func quoteTOMLString(s string) string {
	// JSON string escapes are valid in TOML basic strings. TOML also requires DEL to be escaped.
	quoted, _ := json.Marshal(s)
	return strings.ReplaceAll(string(quoted), "\x7f", `\u007f`)
}

type ApprovalGranular struct {
	SandboxApproval    bool `toml:"sandbox_approval"`
	Rules              bool `toml:"rules"`
	McpElicitations    bool `toml:"mcp_elicitations"`
	RequestPermissions bool `toml:"request_permissions"`
	SkillApproval      bool `toml:"skill_approval"`
}

type Model struct {
	Name                    string       `toml:"name"`
	BaseUrl                 string       `toml:"base_url"`
	WireApi                 ModelApiKind `toml:"wire_api"`
	EnvKey                  string       `toml:"env_key,omitempty"`
	ExperimentalBearerToken string       `toml:"experimental_bearer_token,omitempty"`
}

type McpServer struct {
	Url               string            `toml:"url"`
	BearerTokenEnvVar string            `toml:"bearer_token_env_var,omitempty"`
	HttpHeaders       map[string]string `toml:"http_headers,omitempty"`
	ToolTimeoutSec    int               `toml:"tool_timeout_sec"`
}

type ForcedLoginKind string

const (
	LoginChatGPT ForcedLoginKind = "chatgpt"
	LoginApi     ForcedLoginKind = "api"
)

type ReasoningEffort string

const (
	ReasoningEffortLow    ReasoningEffort = "low"
	ReasoningEffortMedium ReasoningEffort = "medium"
	ReasoningEffortHigh   ReasoningEffort = "high"
	ReasoningEffortXHigh  ReasoningEffort = "xhigh"
	ReasoningEffortMax    ReasoningEffort = "max"
	ReasoningEffortUltra  ReasoningEffort = "ultra"
)

type WebSearchKind string

const (
	WebSearchDisabled WebSearchKind = "disabled"
	WebSearchCached   WebSearchKind = "cached"
	WebSearchIndexed  WebSearchKind = "indexed"
	WebSearchLive     WebSearchKind = "live"
)

type SandBoxModeKind string

const (
	SandBoxReadOnly       SandBoxModeKind = "read-only"
	SandBoxWorkSpaceWrite SandBoxModeKind = "workspace-write"
	SandBoxAll            SandBoxModeKind = "danger-full-access"
)

type ModelApiKind string

const (
	ModelApiResponses ModelApiKind = "responses"
)

type TurnType string

const (
	UserMessage         TurnType = "userMessage"
	HookPrompt          TurnType = "hookPrompt"
	AgentMessage        TurnType = "agentMessage"
	FunctionCallOutput  TurnType = "functionCallOutput"
	Plan                TurnType = "plan"
	Reasoning           TurnType = "reasoning"
	CommandExecution    TurnType = "commandExecution"
	FileChange          TurnType = "fileChange"
	McpToolCall         TurnType = "mcpToolCall"
	DynamicToolCall     TurnType = "dynamicToolCall"
	CollabAgentToolCall TurnType = "collabAgentToolCall"
	SubAgentActivity    TurnType = "subAgentActivity"
	WebSearch           TurnType = "webSearch"
	ImageView           TurnType = "imageView"
	Sleep               TurnType = "sleep"
	ImageGeneration     TurnType = "imageGeneration"
	EnteredReviewMode   TurnType = "enteredReviewMode"
	ExitedReviewMode    TurnType = "exitedReviewMode"
	ContextCompaction   TurnType = "contextCompaction"
)

type SummaryItem struct {
	ID   string   `json:"id"`
	Type TurnType `json:"type"`

	// userMessage
	Content []*TextUserInput `json:"content"`

	// agentMessage
	Text string `json:"text"`

	// optional
	CompletedAtMs int64 `json:"completedAtMs"`
}

type TextUserInput struct {
	Text string `json:"text"`
	Type string `json:"type"`
}

type McpToolCallItem struct {
	ID                string          `json:"id"`
	Arguments         json.RawMessage `json:"arguments"`
	Server            string          `json:"server"`
	Result            json.RawMessage `json:"result,omitempty"`
	Status            string          `json:"status"`
	Tool              string          `json:"tool"`
	Type              TurnType        `json:"type"`
	McpAppResourceURI string          `json:"mcpAppResourceUri"`
	McpAppUI          *McpAppUI       `json:"mcpAppUi"`
}

func (i McpToolCallItem) ItemType() TurnType {
	return i.Type
}

type McpAppUI struct {
	ResourceURI               string            `json:"resourceUri"`
	PreferredModelDisplayMode McpAppDisplayMode `json:"preferredModelDisplayMode"`
}

type McpAppDisplayMode string

const (
	McpAppDisplayInline     McpAppDisplayMode = "inline"
	McpAppDisplayFullScreen McpAppDisplayMode = "fullscreen"
)

// AppResource extracts the UI reference from a completed MCP tool call.
func AppResource(raw json.RawMessage) (McpToolCallItem, bool) {
	var item McpToolCallItem
	if err := json.Unmarshal(raw, &item); err != nil {
		return McpToolCallItem{}, false
	}
	if item.Type != McpToolCall || item.Status != "completed" {
		return McpToolCallItem{}, false
	}

	if ui := item.McpAppUI; ui != nil && ui.ResourceURI != "" {
		item.McpAppResourceURI = ui.ResourceURI
	}
	return item, item.McpAppResourceURI != ""
}

type ItemsList struct {
	Data       []*ItemEntry `json:"data"`
	NextCursor string       `json:"nextCursor"`
}

type ItemEntry struct {
	Item          ThreadItem `json:"item"`
	TurnId        string     `json:"turnId"`
	StartedAtMs   int64      `json:"startedAtMs"`
	CompletedAtMs int64      `json:"completedAtMs"`
}

type ThreadItem struct {
	ThreadItemItf
}

func (i *ThreadItem) UnmarshalJSON(content []byte) error {
	var base ThreadItemBase
	if err := json.Unmarshal(content, &base); err != nil {
		return err
	}

	// 仅包含了必要的部分字段，不解析具体详细信息
	var item ThreadItemItf
	switch base.Type {
	case UserMessage:
		item = &UserMessageItem{}
	case AgentMessage:
		item = &AgentMessageItem{}
	case Reasoning:
		item = &ReasoningItem{}
	case McpToolCall:
		item = &McpToolCallItem{}
	case Plan:
		item = &PlanItem{}
	case CommandExecution:
		item = &CommandExecItem{}
	default:
		// 其他类型忽略，不做解析
		return nil
	}

	if err := json.Unmarshal(content, &item); err != nil {
		return err
	}
	i.ThreadItemItf = item
	return nil
}

type ThreadItemBase struct {
	ID   string   `json:"id"`
	Type TurnType `json:"type"`
}

type ThreadItemItf interface {
	ItemType() TurnType
}

type UserMessageItem struct {
	ThreadItemBase
	Content []*TextUserInput `json:"content"`
}

func (i UserMessageItem) ItemType() TurnType {
	return i.Type
}

type AgentMessageItem struct {
	ThreadItemBase
	Text  string        `json:"text"`
	Phase *MessagePhase `json:"phase"` // nil 表示阶段未知，兼容旧消息
}

func (i AgentMessageItem) ItemType() TurnType {
	return i.Type
}

type MessagePhase string

const (
	MessagePhaseCommentary    MessagePhase = "commentary"     // mid-turn assistant text
	MessagePhasePartialAnswer MessagePhase = "partial_answer" // stable answer text
	MessagePhaseFinalAnswer   MessagePhase = "final_answer"   // the assistant's declared terminal answer text
)

type ReasoningItem struct {
	ThreadItemBase
	Content []string `json:"content"`
	Summary []string `json:"summary"`
}

func (i ReasoningItem) ItemType() TurnType {
	return i.Type
}

type PlanItem struct {
	ThreadItemBase
	Text string `json:"text"`
}

func (i PlanItem) ItemType() TurnType {
	return i.Type
}

type CommandExecItem struct {
	ThreadItemBase
	Command string `json:"command"`
	Cwd     string `json:"cwd"`
}

func (i CommandExecItem) ItemType() TurnType {
	return i.Type
}
