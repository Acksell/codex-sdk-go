package codex

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/pmenglund/codex-sdk-go/protocol"
)

func TestThreadParamsTypedSandbox(t *testing.T) {
	params, err := ThreadStartOptions{Sandbox: SandboxModeReadOnly}.toParams()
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

	// Unset stays omitted.
	resume, err := ThreadResumeOptions{ThreadID: "t"}.toParams()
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

func TestTurnParamsTypedEffortAndSummary(t *testing.T) {
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		Effort:  ReasoningEffortLow,
		Summary: ReasoningSummaryConcise,
	})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.Effort == nil || *params.Effort != ReasoningEffortLow {
		t.Fatalf("Effort = %v", params.Effort)
	}
	if params.Summary == nil || *params.Summary != ReasoningSummaryConcise {
		t.Fatalf("Summary = %v", params.Summary)
	}

	// Empty selections stay omitted.
	params, err = buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.Effort != nil || params.Summary != nil {
		t.Errorf("unset effort/summary = %v %v, want nil", params.Effort, params.Summary)
	}
}

func TestApprovalPolicyFlattenedComposition(t *testing.T) {
	// Preset form.
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{ApprovalPolicy: ApprovalPolicyNever})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.ApprovalPolicy == nil || params.ApprovalPolicy.Preset != protocol.AskForApprovalNever {
		t.Fatalf("ApprovalPolicy = %+v", params.ApprovalPolicy)
	}

	// Granular form.
	granular := &protocol.GranularAskForApproval{Rules: true, SandboxApproval: true, McpElicitations: true}
	params, err = buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{ApprovalGranular: granular})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.ApprovalPolicy == nil || params.ApprovalPolicy.Granular != granular {
		t.Fatalf("ApprovalPolicy = %+v", params.ApprovalPolicy)
	}

	// Setting both is the one remaining runtime error — everything else
	// this file used to test is now a compile error.
	_, err = buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		ApprovalPolicy:   ApprovalPolicyNever,
		ApprovalGranular: granular,
	})
	if err == nil {
		t.Error("preset+granular accepted, want conflict error")
	}
}

func TestTurnParamsTypedSandboxPolicy(t *testing.T) {
	params, err := buildTurnParams("t", []Input{TextInput("hi")}, &TurnOptions{
		SandboxPolicy: &protocol.SandboxPolicy{WorkspaceWrite: &protocol.WorkspaceWriteSandboxPolicy{NetworkAccess: true}},
	})
	if err != nil {
		t.Fatalf("buildTurnParams: %v", err)
	}
	if params.SandboxPolicy == nil || params.SandboxPolicy.WorkspaceWrite == nil || !params.SandboxPolicy.WorkspaceWrite.NetworkAccess {
		t.Fatalf("SandboxPolicy = %+v", params.SandboxPolicy)
	}
	wire, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if !strings.Contains(string(wire), `"sandboxPolicy":{"networkAccess":true,"type":"workspaceWrite"}`) {
		t.Errorf("wire = %s", wire)
	}
}
