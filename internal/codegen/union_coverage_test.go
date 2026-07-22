package main

import (
	"os"
	"testing"
)

// TestAllPayloadUnionsFullyTyped checks, against a full schema export (produced by
// `codex app-server generate-json-schema`), that every payload union can be
// fully typed. Run it when bumping the pinned codex version: if a new codex
// release introduces a schema shape the field mapping can't express, this
// fails first, and the fix is a small addition to variantFieldGoType —
// fields are never silently degraded to raw JSON. The method-discriminated
// envelope unions are the only ones allowed to stay opaque.
// Opt-in via CODEX_SCHEMA_DIR.
func TestAllPayloadUnionsFullyTyped(t *testing.T) {
	schemaDir := os.Getenv("CODEX_SCHEMA_DIR")
	if schemaDir == "" {
		t.Skip("set CODEX_SCHEMA_DIR to run the expansion census against a schema export")
	}

	unions, err := collectDiscriminatedUnions(schemaDir, true)
	if err != nil {
		t.Fatalf("collect: %v (an unsupported construct needs a variantFieldGoType mapper case)", err)
	}

	expanded, opaque := 0, 0
	for name, union := range unions {
		if union.Discriminator == "method" {
			opaque++
			if len(union.Variants) != 0 {
				t.Errorf("envelope union %s unexpectedly expanded", name)
			}
			continue
		}
		expanded++
		if len(union.Variants) == 0 {
			t.Errorf("payload union %s (discriminator %q) has no variants", name, union.Discriminator)
		}
	}
	t.Logf("census: %d payload unions expanded, %d envelope unions opaque, of %d total", expanded, opaque, len(unions))
	if opaque != 3 {
		t.Errorf("envelope union count = %d, want 3 (ClientRequest, ServerRequest, ServerNotification)", opaque)
	}
}
