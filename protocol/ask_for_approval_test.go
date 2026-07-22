package protocol

import (
	"encoding/json"
	"testing"
)

func TestAskForApprovalPresetRoundTrip(t *testing.T) {
	data, err := json.Marshal(AskForApproval{Preset: AskForApprovalNever})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != `"never"` {
		t.Errorf("marshal = %s", data)
	}

	var back AskForApproval
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.Preset != AskForApprovalNever || back.Granular != nil {
		t.Errorf("round-trip = %+v", back)
	}
}

func TestAskForApprovalGranularRoundTrip(t *testing.T) {
	policy := AskForApproval{Granular: &GranularAskForApproval{
		McpElicitations: true,
		Rules:           true,
		SandboxApproval: true,
		SkillApproval:   true,
	}}
	data, err := json.Marshal(policy)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"granular":{"mcp_elicitations":true,"rules":true,"sandbox_approval":true,"skill_approval":true}}`
	if string(data) != want {
		t.Errorf("marshal = %s, want %s", data, want)
	}

	var back AskForApproval
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.Granular == nil || !back.Granular.SandboxApproval || back.Preset != "" {
		t.Errorf("round-trip = %+v", back)
	}
}

func TestAskForApprovalExactlyOneEnforced(t *testing.T) {
	if _, err := json.Marshal(AskForApproval{}); err == nil {
		t.Error("empty AskForApproval marshaled, want error")
	}
	both := AskForApproval{Preset: AskForApprovalNever, Granular: &GranularAskForApproval{}}
	if _, err := json.Marshal(both); err == nil {
		t.Error("both-set AskForApproval marshaled, want error")
	}
}

func TestAskForApprovalRejectsWrongShapes(t *testing.T) {
	var policy AskForApproval
	if err := json.Unmarshal([]byte(`{"notGranular":true}`), &policy); err == nil {
		t.Error("object without granular accepted, want error")
	}
	if err := json.Unmarshal([]byte(`42`), &policy); err == nil {
		t.Error("number accepted, want error")
	}
}
