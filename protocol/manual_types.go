package protocol

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Thread represents a minimal thread descriptor used in thread responses.
type Thread struct {
	ID string `json:"id,omitempty"`
}

// ThreadResponse is the shared shape for thread/start and thread/resume responses.
type ThreadResponse struct {
	ThreadID string  `json:"threadId,omitempty"`
	Thread   *Thread `json:"thread,omitempty"`
}

// ThreadStartResponse is the response payload for thread/start.
type ThreadStartResponse = ThreadResponse

// ThreadResumeResponse is the response payload for thread/resume.
type ThreadResumeResponse = ThreadResponse

// ThreadStartParams is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type ThreadStartParams struct {
	Model                 *string         `json:"model,omitempty"`
	ModelProvider         *string         `json:"modelProvider,omitempty"`
	ServiceTier           *string         `json:"serviceTier,omitempty"`
	Cwd                   *string         `json:"cwd,omitempty"`
	ApprovalPolicy        *AskForApproval `json:"approvalPolicy,omitempty"`
	Sandbox               *SandboxMode    `json:"sandbox,omitempty"`
	Config                *map[string]any `json:"config,omitempty"`
	ServiceName           *string         `json:"serviceName,omitempty"`
	BaseInstructions      *string         `json:"baseInstructions,omitempty"`
	DeveloperInstructions *string         `json:"developerInstructions,omitempty"`
	Ephemeral             *bool           `json:"ephemeral,omitempty"`
}

// ThreadResumeParams is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type ThreadResumeParams struct {
	ThreadID              string          `json:"threadId"`
	Model                 *string         `json:"model,omitempty"`
	ModelProvider         *string         `json:"modelProvider,omitempty"`
	ServiceTier           *string         `json:"serviceTier,omitempty"`
	Cwd                   *string         `json:"cwd,omitempty"`
	ApprovalPolicy        *AskForApproval `json:"approvalPolicy,omitempty"`
	Sandbox               *SandboxMode    `json:"sandbox,omitempty"`
	Config                *map[string]any `json:"config,omitempty"`
	BaseInstructions      *string         `json:"baseInstructions,omitempty"`
	DeveloperInstructions *string         `json:"developerInstructions,omitempty"`
}

// ThreadForkParams is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type ThreadForkParams struct {
	ThreadID              string          `json:"threadId"`
	Ephemeral             *bool           `json:"ephemeral,omitempty"`
	Model                 *string         `json:"model,omitempty"`
	ModelProvider         *string         `json:"modelProvider,omitempty"`
	ServiceTier           *string         `json:"serviceTier,omitempty"`
	LastTurnID            *string         `json:"lastTurnId,omitempty"`
	Cwd                   *string         `json:"cwd,omitempty"`
	ApprovalPolicy        *AskForApproval `json:"approvalPolicy,omitempty"`
	Sandbox               *SandboxMode    `json:"sandbox,omitempty"`
	Config                *map[string]any `json:"config,omitempty"`
	BaseInstructions      *string         `json:"baseInstructions,omitempty"`
	DeveloperInstructions *string         `json:"developerInstructions,omitempty"`
}

// TurnStartParamsInputElem is maintained manually because turn input entries are
// represented by the high-level codex.Input type before marshaling.
type TurnStartParamsInputElem interface{}

// TurnStartParams is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type TurnStartParams struct {
	ThreadID            string                     `json:"threadId"`
	Input               []TurnStartParamsInputElem `json:"input"`
	ClientUserMessageID *string                    `json:"clientUserMessageId,omitempty"`
	Cwd                 *string                    `json:"cwd,omitempty"`
	ApprovalPolicy      *AskForApproval            `json:"approvalPolicy,omitempty"`
	SandboxPolicy       *SandboxPolicy             `json:"sandboxPolicy,omitempty"`
	Model               *string                    `json:"model,omitempty"`
	ServiceTier         *string                    `json:"serviceTier,omitempty"`
	Effort              *ReasoningEffort           `json:"effort,omitempty"`
	// TODO: type as *ReasoningSummary once the generated interface{} fallback
	// is overridden via manualProtocolTypes (needs a full-pipeline regen).
	Summary      *ReasoningSummary `json:"summary,omitempty"`
	OutputSchema json.RawMessage   `json:"outputSchema,omitempty"`
}

// TurnSteerParamsInputElem is retained for source compatibility.
type TurnSteerParamsInputElem = UserInput

// TurnNotification describes turn/started and turn/completed notifications.
type TurnNotification struct {
	ThreadID string                `json:"threadId,omitempty"`
	Turn     *TurnNotificationTurn `json:"turn,omitempty"`
}

// TurnStartedNotification is the payload for turn/started.
type TurnStartedNotification = TurnNotification

// TurnCompletedNotification is the payload for turn/completed.
type TurnCompletedNotification = TurnNotification

// TurnNotificationTurn describes a turn summary in notifications.
type TurnNotificationTurn struct {
	ID     string                 `json:"id,omitempty"`
	Status string                 `json:"status,omitempty"`
	Error  *TurnNotificationError `json:"error,omitempty"`
}

// TurnNotificationError describes a turn error payload.
type TurnNotificationError struct {
	Message string `json:"message,omitempty"`
}

// ItemCompletedNotification is the payload for item/completed.
type ItemCompletedNotification struct {
	ThreadID string          `json:"threadId,omitempty"`
	Item     json.RawMessage `json:"item,omitempty"`
}

// ErrorNotification is the payload for error notifications.
type ErrorNotification struct {
	ThreadID  string                 `json:"threadId,omitempty"`
	WillRetry *bool                  `json:"willRetry,omitempty"`
	Error     *TurnNotificationError `json:"error,omitempty"`
}

// ThreadGoal describes persisted long-running goal metadata for a thread.
type ThreadGoal struct {
	ThreadID        string           `json:"threadId"`
	Objective       string           `json:"objective"`
	Status          ThreadGoalStatus `json:"status"`
	TokenBudget     *int64           `json:"tokenBudget"`
	TokensUsed      int64            `json:"tokensUsed"`
	TimeUsedSeconds int64            `json:"timeUsedSeconds"`
	CreatedAt       int64            `json:"createdAt"`
	UpdatedAt       int64            `json:"updatedAt"`
}

// ThreadGoalUpdatedNotification is the payload for thread/goal/updated.
type ThreadGoalUpdatedNotification struct {
	ThreadID string     `json:"threadId"`
	TurnID   *string    `json:"turnId"`
	Goal     ThreadGoal `json:"goal"`
}

// ThreadGoalGetResponse is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type ThreadGoalGetResponse struct {
	Goal *ThreadGoal `json:"goal"`
}

// ThreadGoalSetResponse is maintained manually because the raw schema currently
// exceeds the generator's capabilities.
type ThreadGoalSetResponse struct {
	Goal ThreadGoal `json:"goal"`
}

// ApplyPatchApprovalParams is maintained manually to keep FileChanges source
// compatible with older untyped callers.
type ApplyPatchApprovalParams struct {
	CallID         string         `json:"callId"`
	ConversationID string         `json:"conversationId"`
	FileChanges    map[string]any `json:"fileChanges"`
	GrantRoot      *string        `json:"grantRoot,omitempty"`
	Reason         *string        `json:"reason,omitempty"`
}

// ApplyPatchApprovalResponse uses the sanitized schema variant because the raw
// schema currently exceeds the generator's capabilities.
type ApplyPatchApprovalResponse = SanitizedApplyPatchApprovalResponse

// ExecCommandApprovalParams uses the sanitized schema variant because the raw
// schema currently exceeds the generator's capabilities.
type ExecCommandApprovalParams = SanitizedExecCommandApprovalParams

// ExecCommandApprovalResponse uses the sanitized schema variant because the raw
// schema currently exceeds the generator's capabilities.
type ExecCommandApprovalResponse = SanitizedExecCommandApprovalResponse

// FileChangeRequestApprovalParams uses the sanitized schema variant because the
// raw schema currently exceeds the generator's capabilities.
type FileChangeRequestApprovalParams = SanitizedFileChangeRequestApprovalParams

// FileChangeRequestApprovalResponse uses the sanitized schema variant because
// the raw schema currently exceeds the generator's capabilities.
type FileChangeRequestApprovalResponse = SanitizedFileChangeRequestApprovalResponse

// ToolRequestUserInputParams uses the sanitized schema variant because the raw
// schema currently exceeds the generator's capabilities.
type ToolRequestUserInputParams = SanitizedToolRequestUserInputParams

// ToolRequestUserInputResponse uses the sanitized schema variant because the raw
// schema currently exceeds the generator's capabilities.
type ToolRequestUserInputResponse = SanitizedToolRequestUserInputResponse

// CommandExecutionRequestApprovalParams is maintained manually because the raw
// schema uses nested unions that the generator does not currently emit.
type CommandExecutionRequestApprovalParams struct {
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId"`
	ItemID   string `json:"itemId"`

	ApprovalID *string `json:"approvalId,omitempty"`
	Reason     *string `json:"reason,omitempty"`

	NetworkApprovalContext          interface{}                        `json:"networkApprovalContext,omitempty"`
	Command                         *string                            `json:"command,omitempty"`
	Cwd                             *string                            `json:"cwd,omitempty"`
	CommandActions                  []interface{}                      `json:"commandActions,omitempty"`
	AdditionalPermissions           interface{}                        `json:"additionalPermissions,omitempty"`
	ProposedExecpolicyAmendment     []string                           `json:"proposedExecpolicyAmendment,omitempty"`
	ProposedNetworkPolicyAmendments []NetworkPolicyAmendment           `json:"proposedNetworkPolicyAmendments,omitempty"`
	AvailableDecisions              []CommandExecutionApprovalDecision `json:"availableDecisions,omitempty"`
}

// CommandExecutionRequestApprovalResponse is maintained manually because the raw
// schema uses nested unions that the generator does not currently emit.
type CommandExecutionRequestApprovalResponse struct {
	Decision CommandExecutionApprovalDecision `json:"decision"`
}

// PermissionsRequestApprovalParams is maintained manually because the raw
// schema uses nested unions that the generator does not currently emit.
type PermissionsRequestApprovalParams struct {
	ThreadID string `json:"threadId"`
	TurnID   string `json:"turnId"`
	ItemID   string `json:"itemId"`

	Reason      *string     `json:"reason,omitempty"`
	Permissions interface{} `json:"permissions"`
}

// PermissionsRequestApprovalResponse is maintained manually because the raw
// schema uses nested unions that the generator does not currently emit.
type PermissionsRequestApprovalResponse struct {
	Permissions interface{} `json:"permissions"`
	Scope       interface{} `json:"scope,omitempty"`
}

// ReasoningSummary selects the reasoning-summary mode. The schema models it
// as a oneOf of two string enums, which the struct generator cannot express;
// on the wire it is a plain string.
type ReasoningSummary string

const (
	ReasoningSummaryAuto     ReasoningSummary = "auto"
	ReasoningSummaryConcise  ReasoningSummary = "concise"
	ReasoningSummaryDetailed ReasoningSummary = "detailed"
	ReasoningSummaryNone     ReasoningSummary = "none"
)

// AskForApprovalPreset is a simple approval-policy preset name.
type AskForApprovalPreset string

const (
	AskForApprovalUntrusted AskForApprovalPreset = "untrusted"
	AskForApprovalOnRequest AskForApprovalPreset = "on-request"
	AskForApprovalNever     AskForApprovalPreset = "never"
)

// GranularAskForApproval configures per-capability approval behavior.
type GranularAskForApproval struct {
	McpElicitations    bool `json:"mcp_elicitations"`
	RequestPermissions bool `json:"request_permissions,omitempty,omitzero"`
	Rules              bool `json:"rules"`
	SandboxApproval    bool `json:"sandbox_approval"`
	SkillApproval      bool `json:"skill_approval,omitempty,omitzero"`
}

// AskForApproval is the approval policy: either a simple preset name or a
// granular policy. Set exactly one field. On the wire the preset form is a
// bare string and the granular form is {"granular": {...}} — the two are
// distinguished by JSON token type, not a discriminator field.
type AskForApproval struct {
	Preset   AskForApprovalPreset
	Granular *GranularAskForApproval
}

func (a AskForApproval) MarshalJSON() ([]byte, error) {
	switch {
	case a.Preset != "" && a.Granular != nil:
		return nil, fmt.Errorf("AskForApproval: both Preset and Granular set, want exactly one")
	case a.Granular != nil:
		return json.Marshal(map[string]*GranularAskForApproval{"granular": a.Granular})
	case a.Preset != "":
		return json.Marshal(string(a.Preset))
	}
	return nil, fmt.Errorf("AskForApproval: no field set")
}

func (a *AskForApproval) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return fmt.Errorf("AskForApproval: empty payload")
	}
	switch trimmed[0] {
	case '"':
		var preset string
		if err := json.Unmarshal(data, &preset); err != nil {
			return err
		}
		*a = AskForApproval{Preset: AskForApprovalPreset(preset)}
		return nil
	case '{':
		var wrapper struct {
			Granular *GranularAskForApproval `json:"granular"`
		}
		if err := json.Unmarshal(data, &wrapper); err != nil {
			return err
		}
		if wrapper.Granular == nil {
			return fmt.Errorf("AskForApproval: object form requires \"granular\"")
		}
		*a = AskForApproval{Granular: wrapper.Granular}
		return nil
	}
	return fmt.Errorf("AskForApproval: want a string or an object")
}
