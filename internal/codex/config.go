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
	Name     *ApprovalPolicyKind `toml:"name"`
	Granular *ApprovalGranular   `toml:"granular"`
}

func (p *ApprovalPolicy) UnmarshalTOML(value any) error {
	switch v := value.(type) {
	case string:
		*p = ApprovalPolicy{Name: (*ApprovalPolicyKind)(&v)}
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
		return []byte(quoteTOMLString(string(*p.Name))), nil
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

type ApprovalPolicyKind string

const (
	ApprovalPolicyKindRequest ApprovalPolicyKind = "on-request"
	ApprovalPolicyKindNever   ApprovalPolicyKind = "never"
)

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

func quoteTOMLString(s string) string {
	// JSON string escapes are valid in TOML basic strings. TOML also requires DEL to be escaped.
	quoted, _ := json.Marshal(s)
	return strings.ReplaceAll(string(quoted), "\x7f", `\u007f`)
}

type Agent struct {
	Name            string          `toml:"name"`
	Description     string          `toml:"description"`
	Instruct        string          `toml:"developer_instructions"`
	Model           string          `toml:"model,omitempty"`
	ReasoningEffort ReasoningEffort `toml:"model_reasoning_effort,omitempty"`
}
