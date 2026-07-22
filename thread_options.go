package codex

import (
	"errors"

	"github.com/pmenglund/codex-sdk-go/protocol"
)

// ThreadStartOptions configures a thread/start request.
type ThreadStartOptions struct {
	Model         string
	ModelProvider string
	ServiceTier   string
	Cwd           string
	// ApprovalPolicy is the simple approval-policy preset; empty keeps the
	// server default. For the granular form set ApprovalGranular instead
	// (exactly one of the two).
	ApprovalPolicy ApprovalPolicy
	// ApprovalGranular is the granular approval-policy object.
	ApprovalGranular *protocol.GranularAskForApproval
	// Sandbox is the sandbox mode preset; empty keeps the server default.
	Sandbox               SandboxMode
	Config                map[string]any
	ServiceName           string
	BaseInstructions      string
	DeveloperInstructions string
	Ephemeral             *bool
}

func (o ThreadStartOptions) toParams() (protocol.ThreadStartParams, error) {
	params := protocol.ThreadStartParams{}
	if o.Model != "" {
		params.Model = stringPtr(o.Model)
	}
	if o.ModelProvider != "" {
		params.ModelProvider = stringPtr(o.ModelProvider)
	}
	if o.ServiceTier != "" {
		params.ServiceTier = stringPtr(o.ServiceTier)
	}
	if o.Cwd != "" {
		params.Cwd = stringPtr(o.Cwd)
	}
	if policy, err := approvalPolicyParam(o.ApprovalPolicy, o.ApprovalGranular); err != nil {
		return params, err
	} else if policy != nil {
		params.ApprovalPolicy = policy
	}
	if o.Sandbox != "" {
		mode := o.Sandbox
		params.Sandbox = &mode
	}
	if o.Config != nil {
		config := o.Config
		params.Config = &config
	}
	if o.ServiceName != "" {
		params.ServiceName = stringPtr(o.ServiceName)
	}
	if o.BaseInstructions != "" {
		params.BaseInstructions = stringPtr(o.BaseInstructions)
	}
	if o.DeveloperInstructions != "" {
		params.DeveloperInstructions = stringPtr(o.DeveloperInstructions)
	}
	params.Ephemeral = o.Ephemeral
	return params, nil
}

// approvalPolicyParam composes the wire approval policy from the flattened
// preset/granular option pair; at most one may be set.
func approvalPolicyParam(preset ApprovalPolicy, granular *protocol.GranularAskForApproval) (*protocol.AskForApproval, error) {
	switch {
	case preset != "" && granular != nil:
		return nil, errors.New("approvalPolicy: set either the preset or ApprovalGranular, not both")
	case preset != "":
		return &protocol.AskForApproval{Preset: preset}, nil
	case granular != nil:
		return &protocol.AskForApproval{Granular: granular}, nil
	}
	return nil, nil
}

// ThreadResumeOptions configures a thread/resume request.
type ThreadResumeOptions struct {
	// ThreadID resumes a persisted thread by id.
	ThreadID      string
	Model         string
	ModelProvider string
	ServiceTier   string
	Cwd           string
	// ApprovalPolicy is the simple approval-policy preset; empty keeps the
	// server default. For the granular form set ApprovalGranular instead
	// (exactly one of the two).
	ApprovalPolicy ApprovalPolicy
	// ApprovalGranular is the granular approval-policy object.
	ApprovalGranular *protocol.GranularAskForApproval
	// Sandbox is the sandbox mode preset; empty keeps the server default.
	Sandbox               SandboxMode
	Config                map[string]any
	BaseInstructions      string
	DeveloperInstructions string
}

func (o ThreadResumeOptions) toParams() (protocol.ThreadResumeParams, error) {
	params := protocol.ThreadResumeParams{}
	if o.ThreadID == "" {
		return params, errors.New("thread id is required")
	}
	params.ThreadID = o.ThreadID
	if o.Model != "" {
		params.Model = stringPtr(o.Model)
	}
	if o.ModelProvider != "" {
		params.ModelProvider = stringPtr(o.ModelProvider)
	}
	if o.ServiceTier != "" {
		params.ServiceTier = stringPtr(o.ServiceTier)
	}
	if o.Cwd != "" {
		params.Cwd = stringPtr(o.Cwd)
	}
	if policy, err := approvalPolicyParam(o.ApprovalPolicy, o.ApprovalGranular); err != nil {
		return params, err
	} else if policy != nil {
		params.ApprovalPolicy = policy
	}
	if o.Sandbox != "" {
		mode := o.Sandbox
		params.Sandbox = &mode
	}
	if o.Config != nil {
		config := o.Config
		params.Config = &config
	}
	if o.BaseInstructions != "" {
		params.BaseInstructions = stringPtr(o.BaseInstructions)
	}
	if o.DeveloperInstructions != "" {
		params.DeveloperInstructions = stringPtr(o.DeveloperInstructions)
	}
	return params, nil
}
