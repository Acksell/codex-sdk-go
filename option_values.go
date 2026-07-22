package codex

import "github.com/pmenglund/codex-sdk-go/protocol"

// ApprovalPolicy is the simple approval-policy preset. For the granular
// object form, set the options' ApprovalGranular field instead.
type ApprovalPolicy = protocol.AskForApprovalPreset

const (
	ApprovalPolicyNever     ApprovalPolicy = "never"
	ApprovalPolicyOnFailure ApprovalPolicy = "on-failure"
	ApprovalPolicyOnRequest ApprovalPolicy = "on-request"
	ApprovalPolicyUntrusted ApprovalPolicy = "untrusted"
)

// SandboxMode is a typed alias for simple sandbox mode values.
type SandboxMode = protocol.SandboxMode

const (
	SandboxModeReadOnly         SandboxMode = protocol.SandboxModeReadOnly
	SandboxModeWorkspaceWrite   SandboxMode = protocol.SandboxModeWorkspaceWrite
	SandboxModeDangerFullAccess SandboxMode = protocol.SandboxModeDangerFullAccess
)

// ReasoningSummary is a typed alias for reasoning-summary modes.
type ReasoningSummary = protocol.ReasoningSummary

const (
	ReasoningSummaryAuto     ReasoningSummary = protocol.ReasoningSummaryAuto
	ReasoningSummaryConcise  ReasoningSummary = protocol.ReasoningSummaryConcise
	ReasoningSummaryDetailed ReasoningSummary = protocol.ReasoningSummaryDetailed
	ReasoningSummaryNone     ReasoningSummary = protocol.ReasoningSummaryNone
)

// ReasoningEffort is a typed alias for standard effort values.
type ReasoningEffort = protocol.ReasoningEffort

const (
	ReasoningEffortNone    ReasoningEffort = "none"
	ReasoningEffortMinimal ReasoningEffort = "minimal"
	ReasoningEffortLow     ReasoningEffort = "low"
	ReasoningEffortMedium  ReasoningEffort = "medium"
	ReasoningEffortHigh    ReasoningEffort = "high"
	ReasoningEffortXHigh   ReasoningEffort = "xhigh"
)
