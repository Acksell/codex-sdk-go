package main

import (
	"encoding/json"
	"testing"
)

func TestVariantFieldGoType(t *testing.T) {
	cases := []struct {
		name   string
		schema string
		want   string
	}{
		{"ref", `{"$ref":"#/definitions/NetworkAccess"}`, "NetworkAccess"},
		{"allOf ref with default", `{"default":"restricted","allOf":[{"$ref":"#/definitions/NetworkAccess"}]}`, "NetworkAccess"},
		{"nullable ref", `{"anyOf":[{"$ref":"#/definitions/MemoryCitation"},{"type":"null"}]}`, "*MemoryCitation"},
		{"nullable string", `{"type":["string","null"]}`, "*string"},
		{"nullable array of refs", `{"type":["array","null"],"items":{"$ref":"#/definitions/AbsolutePathBuf"}}`, "[]AbsolutePathBuf"},
		{"free-form true schema", `true`, "json.RawMessage"},
		{"array of free-form items", `{"type":"array","items":true}`, "[]json.RawMessage"},
		{"array without items", `{"type":"array"}`, "[]json.RawMessage"},
		{"array of ref items", `{"type":"array","items":{"$ref":"#/definitions/AbsolutePathBuf"}}`, "[]AbsolutePathBuf"},
		{"map of refs", `{"type":"object","additionalProperties":{"$ref":"#/definitions/CollabAgentState"}}`, "map[string]CollabAgentState"},
		{"map of free-form", `{"type":"object","additionalProperties":true}`, "map[string]json.RawMessage"},
		{"inline enum", `{"type":"string","enum":["a","b"]}`, "string"},
		{"boolean", `{"type":"boolean","default":false}`, "bool"},
		{"integer", `{"type":"integer"}`, "int"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := variantFieldGoType("U", "k", "f", json.RawMessage(tc.schema))
			if err != nil {
				t.Fatalf("variantFieldGoType(%s) error: %v", tc.schema, err)
			}
			if got != tc.want {
				t.Errorf("variantFieldGoType(%s) = %q, want %q", tc.schema, got, tc.want)
			}
		})
	}

	if _, err := variantFieldGoType("U", "k", "f", json.RawMessage(`{"type":"object","properties":{"x":{"type":"string"}}}`)); err == nil {
		t.Error("inline nested object accepted, want loud failure")
	}
}

func TestExportedFieldName(t *testing.T) {
	cases := map[string]string{
		"senderThreadId":    "SenderThreadID",
		"receiverThreadIds": "ReceiverThreadIDs",
		"url":               "URL",
		"id":                "ID",
		"networkAccess":     "NetworkAccess",
		"writable_roots":    "WritableRoots",
	}
	for in, want := range cases {
		if got := exportedFieldName(in); got != want {
			t.Errorf("exportedFieldName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIsExportedGoIdentifier(t *testing.T) {
	valid := []string{"WorkspaceWriteSandboxPolicy", "A", "X9_y"}
	invalid := []string{"", "ApiKeyv2::LoginAccountParams", "lower", "9Lead", "With-Dash"}
	for _, s := range valid {
		if !isExportedGoIdentifier(s) {
			t.Errorf("isExportedGoIdentifier(%q) = false, want true", s)
		}
	}
	for _, s := range invalid {
		if isExportedGoIdentifier(s) {
			t.Errorf("isExportedGoIdentifier(%q) = true, want false", s)
		}
	}
}

func TestRefIdentifiers(t *testing.T) {
	cases := map[string][]string{
		"NetworkAccess":               {"NetworkAccess"},
		"*MemoryCitation":             {"MemoryCitation"},
		"[]AbsolutePathBuf":           {"AbsolutePathBuf"},
		"map[string]CollabAgentState": {"CollabAgentState"},
		"[]json.RawMessage":           nil,
		"*string":                     nil,
		"bool":                        nil,
	}
	for in, want := range cases {
		got := refIdentifiers(in)
		if len(got) != len(want) || (len(want) == 1 && got[0] != want[0]) {
			t.Errorf("refIdentifiers(%q) = %v, want %v", in, got, want)
		}
	}
}

// The fixture carries the real SandboxPolicy definition, so rendering it
// exercises variant structs, the tagged sum type, and the envelope rule
// (the fixture's method-discriminated unions must stay opaque).
func TestFixtureExpansionCoversSumTypes(t *testing.T) {
	unions, err := collectDiscriminatedUnions("testdata", false)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	sandbox, ok := unions["SandboxPolicy"]
	if !ok {
		t.Fatal("fixture lost SandboxPolicy")
	}
	if len(sandbox.Variants) != 4 {
		t.Fatalf("SandboxPolicy variants = %d, want 4", len(sandbox.Variants))
	}
	var workspace *unionVariant
	for i := range sandbox.Variants {
		if sandbox.Variants[i].Kind == "workspaceWrite" {
			workspace = &sandbox.Variants[i]
		}
	}
	if workspace == nil || workspace.TypeName != "WorkspaceWriteSandboxPolicy" {
		t.Fatalf("workspaceWrite variant = %+v", workspace)
	}
	if len(workspace.Fields) != 4 {
		t.Errorf("workspaceWrite fields = %d, want 4", len(workspace.Fields))
	}
}
