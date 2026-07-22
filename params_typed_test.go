package codex

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pmenglund/codex-sdk-go/protocol"
)

func TestThreadParamsTypedSandbox(t *testing.T) {
	params, err := ThreadStartOptions{SandboxPolicy: SandboxModeReadOnly}.toParams()
	if err != nil {
		t.Fatalf("toParams: %v", err)
	}
	if params.Sandbox == nil || *params.Sandbox != protocol.SandboxModeReadOnly {
		t.Fatalf("Sandbox = %v", params.Sandbox)
	}
	wire, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(wire), `"sandbox":"read-only"`) {
		t.Errorf("wire = %s", wire)
	}

	// Plain strings keep working through the any-typed option.
	resume, err := ThreadResumeOptions{ThreadID: "t", Sandbox: "workspace-write"}.toParams()
	if err != nil {
		t.Fatalf("toParams: %v", err)
	}
	if resume.Sandbox == nil || *resume.Sandbox != protocol.SandboxModeWorkspaceWrite {
		t.Fatalf("Sandbox = %v", resume.Sandbox)
	}

	// Unset stays omitted.
	resume, err = ThreadResumeOptions{ThreadID: "t"}.toParams()
	if err != nil {
		t.Fatalf("toParams: %v", err)
	}
	if resume.Sandbox != nil {
		t.Errorf("unset Sandbox = %v, want nil", resume.Sandbox)
	}
	wire, _ = json.Marshal(resume)
	if strings.Contains(string(wire), "sandbox") {
		t.Errorf("wire carries sandbox despite unset option: %s", wire)
	}
}

func TestTurnParamsTypedEffort(t *testing.T) {
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{Effort: ReasoningEffortLow})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.Effort == nil || *params.Effort != protocol.ReasoningEffort("low") {
		t.Fatalf("Effort = %v", params.Effort)
	}

	// A value that cannot be an effort fails loudly instead of passing
	// through as raw bytes.
	if _, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{Effort: map[string]any{"x": 1}}); err == nil {
		t.Error("non-string effort accepted, want error")
	}
}

func TestTurnParamsTypedApprovalPolicy(t *testing.T) {
	// A facade constant string converts to the preset form.
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{ApprovalPolicy: ApprovalPolicyNever})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.ApprovalPolicy == nil || params.ApprovalPolicy.Preset != protocol.AskForApprovalNever {
		t.Fatalf("ApprovalPolicy = %+v", params.ApprovalPolicy)
	}

	// A granular object converts to the granular form.
	params, err = buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		ApprovalPolicy: map[string]any{"granular": map[string]any{
			"mcp_elicitations": true, "rules": true, "sandbox_approval": false,
		}},
	})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.ApprovalPolicy == nil || params.ApprovalPolicy.Granular == nil || !params.ApprovalPolicy.Granular.Rules {
		t.Fatalf("ApprovalPolicy = %+v", params.ApprovalPolicy)
	}

	// Garbage fails at build time, not at the server.
	if _, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{ApprovalPolicy: 42}); err == nil {
		t.Error("numeric approval policy accepted, want error")
	}
}

func TestTurnParamsTypedSandboxPolicy(t *testing.T) {
	// Typed union construction flows straight through.
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		SandboxPolicy: protocol.SandboxPolicy{WorkspaceWrite: &protocol.WorkspaceWriteSandboxPolicy{NetworkAccess: true}},
	})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.SandboxPolicy == nil || params.SandboxPolicy.WorkspaceWrite == nil || !params.SandboxPolicy.WorkspaceWrite.NetworkAccess {
		t.Fatalf("SandboxPolicy = %+v", params.SandboxPolicy)
	}

	// Tagged maps keep working.
	params, err = buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		SandboxPolicy: map[string]any{"type": "dangerFullAccess"},
	})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.SandboxPolicy == nil || params.SandboxPolicy.DangerFullAccess == nil {
		t.Fatalf("SandboxPolicy = %+v", params.SandboxPolicy)
	}

	// A bare SandboxMode string was never valid on this field (the server
	// rejects it); it now fails at params-build time with a local error.
	if _, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		SandboxPolicy: SandboxModeWorkspaceWrite,
	}); err == nil {
		t.Error("bare mode string accepted, want error")
	}
}
