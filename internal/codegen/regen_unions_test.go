package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// declaredProtocolTypes scans the protocol package for declared type names,
// excluding the file being regenerated, so supplemental generation knows
// which referenced definitions already exist.
func declaredProtocolTypes(dir, excludeFile string) (map[string]struct{}, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	declared := make(map[string]struct{})
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || name == excludeFile {
			continue
		}
		file, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			line := scanner.Text()
			if !strings.HasPrefix(line, "type ") {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				declared[fields[1]] = struct{}{}
			}
		}
		if err := scanner.Err(); err != nil {
			file.Close()
			return nil, err
		}
		file.Close()
	}
	return declared, nil
}

// TestRegenerateUnionsFromSchemaDir is a development harness: it regenerates
// protocol/unions_gen.go from an exported schema directory (e.g. the output
// of `codex app-server generate-json-schema`) without requiring the full
// cargo-based pipeline. Opt-in via env:
//
//	CODEX_SCHEMA_DIR=/path/to/schemas \
//	CODEX_UNIONS_OUT=/path/to/protocol \
//	CODEX_COMMIT=<commit for the header> \
//	go test ./internal/codegen -run TestRegenerateUnionsFromSchemaDir
func TestRegenerateUnionsFromSchemaDir(t *testing.T) {
	schemaDir := os.Getenv("CODEX_SCHEMA_DIR")
	if schemaDir == "" {
		t.Skip("set CODEX_SCHEMA_DIR, CODEX_UNIONS_OUT, CODEX_COMMIT to regenerate unions_gen.go")
	}
	outDir := os.Getenv("CODEX_UNIONS_OUT")
	commit := os.Getenv("CODEX_COMMIT")
	if outDir == "" || commit == "" {
		t.Fatal("CODEX_UNIONS_OUT and CODEX_COMMIT are required with CODEX_SCHEMA_DIR")
	}

	unions, err := collectDiscriminatedUnions(schemaDir, true)
	if err != nil {
		t.Fatalf("collect unions: %v", err)
	}
	defs, err := collectDefinitions(schemaDir)
	if err != nil {
		t.Fatalf("collect definitions: %v", err)
	}
	existing, err := declaredProtocolTypes(outDir, "unions_gen.go")
	if err != nil {
		t.Fatalf("scan existing protocol types: %v", err)
	}
	supplements, err := supplementalUnionTypes(unions, defs, existing)
	if err != nil {
		t.Fatalf("supplemental types: %v", err)
	}
	source := renderDiscriminatedUnionTypes(unions, supplements, commit)
	if len(source) == 0 {
		t.Fatal("no unions rendered")
	}
	if err := writeGoFile(outDir, "unions_gen.go", source); err != nil {
		raw := filepath.Join(outDir, "unions_gen.go.raw")
		_ = os.WriteFile(raw, source, 0o644)
		t.Fatalf("write unions_gen.go: %v (raw dumped to %s)", err, raw)
	}
	t.Logf("wrote %s with %d unions", filepath.Join(outDir, "unions_gen.go"), len(unions))
}
