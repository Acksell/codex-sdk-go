package protocol

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSandboxPolicyConstructAndMarshal(t *testing.T) {
	cases := []struct {
		name   string
		policy SandboxPolicy
		want   string
	}{
		{
			"bare danger full access",
			SandboxPolicy{DangerFullAccess: &DangerFullAccessSandboxPolicy{}},
			`{"type":"dangerFullAccess"}`,
		},
		{
			"workspace write with options",
			SandboxPolicy{WorkspaceWrite: &WorkspaceWriteSandboxPolicy{
				NetworkAccess: true,
				WritableRoots: []AbsolutePathBuf{"/srv/extra"},
			}},
			`{"networkAccess":true,"type":"workspaceWrite","writableRoots":["/srv/extra"]}`,
		},
		{
			"read only defaults",
			SandboxPolicy{ReadOnly: &ReadOnlySandboxPolicy{}},
			`{"type":"readOnly"}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.policy)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if string(data) != tc.want {
				t.Errorf("marshal = %s, want %s", data, tc.want)
			}
		})
	}
}

func TestSandboxPolicyUnmarshalPopulatesVariant(t *testing.T) {
	var policy SandboxPolicy
	payload := `{"type":"workspaceWrite","networkAccess":true,"writableRoots":["/srv/x"]}`
	if err := json.Unmarshal([]byte(payload), &policy); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if policy.WorkspaceWrite == nil {
		t.Fatal("WorkspaceWrite variant not populated")
	}
	if !policy.WorkspaceWrite.NetworkAccess || len(policy.WorkspaceWrite.WritableRoots) != 1 {
		t.Errorf("variant = %+v", policy.WorkspaceWrite)
	}
	if policy.ReadOnly != nil || policy.DangerFullAccess != nil || policy.ExternalSandbox != nil {
		t.Error("other variant pointers should be nil")
	}
	if policy.Kind() != SandboxPolicyKindWorkspaceWrite || !policy.IsKnown() {
		t.Errorf("Kind = %q IsKnown = %t", policy.Kind(), policy.IsKnown())
	}
	// Round-trip is lossless via the retained raw payload.
	out, err := json.Marshal(policy)
	if err != nil {
		t.Fatalf("re-marshal: %v", err)
	}
	if string(out) != payload {
		t.Errorf("round-trip = %s, want %s", out, payload)
	}
}

func TestSandboxPolicyUnknownKindTolerated(t *testing.T) {
	var policy SandboxPolicy
	payload := `{"type":"quantumSandbox","entangled":true}`
	if err := json.Unmarshal([]byte(payload), &policy); err != nil {
		t.Fatalf("unmarshal unknown kind: %v", err)
	}
	if policy.IsKnown() {
		t.Error("unknown kind reported as known")
	}
	if policy.Kind() != "quantumSandbox" {
		t.Errorf("Kind = %q", policy.Kind())
	}
	out, err := json.Marshal(policy)
	if err != nil {
		t.Fatalf("re-marshal: %v", err)
	}
	if string(out) != payload {
		t.Errorf("unknown kind round-trip = %s, want %s", out, payload)
	}
}

func TestSandboxPolicyExactlyOneVariantEnforced(t *testing.T) {
	policy := SandboxPolicy{
		ReadOnly:       &ReadOnlySandboxPolicy{},
		WorkspaceWrite: &WorkspaceWriteSandboxPolicy{},
	}
	if _, err := json.Marshal(policy); err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Errorf("two variants marshaled without error: %v", err)
	}
}

func TestSandboxPolicyZeroValueMarshalsNull(t *testing.T) {
	data, err := json.Marshal(SandboxPolicy{})
	if err != nil {
		t.Fatalf("marshal zero value: %v", err)
	}
	if string(data) != "null" {
		t.Errorf("zero value = %s, want null", data)
	}
}

func TestThreadItemAgentMessageRoundTrip(t *testing.T) {
	item := ThreadItem{AgentMessage: &AgentMessageThreadItem{ID: "m1", Text: "hi"}}
	data, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if string(data) != `{"id":"m1","text":"hi","type":"agentMessage"}` {
		t.Errorf("marshal = %s", data)
	}

	var back ThreadItem
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if back.AgentMessage == nil || back.AgentMessage.Text != "hi" || back.AgentMessage.ID != "m1" {
		t.Errorf("round-trip variant = %+v", back.AgentMessage)
	}
	if back.AgentMessage.MemoryCitation != nil {
		t.Error("absent nullable ref should stay nil")
	}
}

func TestThreadItemMapAndEnumFields(t *testing.T) {
	payload := `{"type":"collabAgentToolCall","id":"c1","senderThreadId":"t0",` +
		`"receiverThreadIds":["t1"],"status":"inProgress","tool":"spawnAgent",` +
		`"agentsStates":{"t1":{}}}`
	var item ThreadItem
	if err := json.Unmarshal([]byte(payload), &item); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	call := item.CollabAgentToolCall
	if call == nil {
		t.Fatal("CollabAgentToolCall variant not populated")
	}
	if call.Status != CollabAgentToolCallStatusInProgress || call.Tool != CollabAgentToolSpawnAgent {
		t.Errorf("enum fields = %q %q", call.Status, call.Tool)
	}
	if call.SenderThreadID != "t0" {
		t.Errorf("SenderThreadID = %q", call.SenderThreadID)
	}
	if _, ok := call.AgentsStates["t1"]; !ok {
		t.Errorf("map field = %+v", call.AgentsStates)
	}
}

func TestNewSandboxPolicyStillAcceptsMaps(t *testing.T) {
	policy, err := NewSandboxPolicy(map[string]any{"type": "readOnly", "networkAccess": true})
	if err != nil {
		t.Fatalf("NewSandboxPolicy: %v", err)
	}
	if policy.ReadOnly == nil || !policy.ReadOnly.NetworkAccess {
		t.Errorf("variant = %+v", policy.ReadOnly)
	}
}
