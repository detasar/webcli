package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := Execute(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCLIWorkflow(t *testing.T) {
	cacheDir := t.TempDir()
	code, stdout, stderr := run("--cache-dir", cacheDir, "sync", "--site", "openai-docs", "--json")
	if code != 0 {
		t.Fatalf("sync code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("sync json: %v", err)
	}
	if payload["site"] != "openai-docs" {
		t.Fatalf("sync payload = %#v", payload)
	}
	code, stdout, stderr = run("--cache-dir", cacheDir, "search", "--site", "openai-docs", "responses api", "--json")
	if code != 0 {
		t.Fatalf("search code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "api/docs/guides/migrate-to-responses") || !strings.Contains(stdout, "next_actions") {
		t.Fatalf("search stdout = %s", stdout)
	}
	code, stdout, stderr = run("--cache-dir", cacheDir, "show", "--site", "openai-docs", "api/docs/guides/migrate-to-responses", "--json")
	if code != 0 || !strings.Contains(stdout, "Migrate to Responses API") {
		t.Fatalf("show code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	code, stdout, stderr = run("--cache-dir", cacheDir, "snapshot", "--site", "openai-docs", "--jsonl")
	if code != 0 || !strings.Contains(stdout, "api/docs/guides/migrate-to-responses") {
		t.Fatalf("snapshot code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
}

func TestCLIUnknownDocumentReturnsJSONError(t *testing.T) {
	cacheDir := t.TempDir()
	code, _, _ := run("--cache-dir", cacheDir, "sync", "--site", "openai-docs", "--json")
	if code != 0 {
		t.Fatalf("sync failed")
	}
	code, _, stderr := run("--cache-dir", cacheDir, "show", "--site", "openai-docs", "missing", "--json")
	if code == 0 || !strings.Contains(stderr, "NOT_FOUND") {
		t.Fatalf("code=%d stderr=%s", code, stderr)
	}
}

func TestCLIConnector(t *testing.T) {
	code, stdout, stderr := run("connector", "--site", "openai-docs", "--json")
	if code != 0 {
		t.Fatalf("connector code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "CLI is the new MCP") || !strings.Contains(stdout, "agent-connector.schema.json") {
		t.Fatalf("connector stdout = %s", stdout)
	}
}
