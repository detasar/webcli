package safety

import "testing"

func TestRedactSensitiveValues(t *testing.T) {
	got := Redact("token=secretvalue user@example.com sk-abcdefghijklmnop")
	if got == "token=secretvalue user@example.com sk-abcdefghijklmnop" || got == "" {
		t.Fatalf("redaction failed: %s", got)
	}
}
