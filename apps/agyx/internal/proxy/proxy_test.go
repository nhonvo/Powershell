package proxy

import (
	"testing"
)

func TestProxy_GetRegisteredTools(t *testing.T) {
	tools := GetRegisteredTools()
	if len(tools) != 5 {
		t.Fatalf("expected 5 active tools, got %d", len(tools))
	}
}

func TestProxy_ResolveTool(t *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"switch", "agyswitch"},
		{"s", "agyswitch"},
		{"acc", "agyswitch"},
		{"vault", "agyswitch"},
		{"quota", "agyswitch"},
		{"term", "agyterm"},
		{"t", "agyterm"},
		{"theme", "agyterm"},
		{"font", "agyterm"},
		{"aws", "aws"},
		{"cloud", "aws"},
		{"s3", "aws"},
		{"localstack", "aws"},
		{"bot", "agybot"},
		{"b", "agybot"},
		{"telegram", "agybot"},
		{"tg", "agybot"},
		{"port", "agyport"},
		{"ports", "agyport"},
		{"killport", "agyport"},
		{"kp", "agyport"},
	}

	for _, c := range cases {
		tool := ResolveTool(c.input)
		if tool == nil {
			t.Errorf("failed to resolve %s", c.input)
		} else if tool.BinaryName != c.expected {
			t.Errorf("for input %s, expected %s, got %s", c.input, c.expected, tool.BinaryName)
		}
	}

	retired := []string{"proj", "git", "docker", "mobile", "ollama", "review"}
	for _, r := range retired {
		if tool := ResolveTool(r); tool != nil {
			t.Errorf("expected retired tool %q to be unregistered, got %s", r, tool.BinaryName)
		}
	}
}

func TestProxy_FindBinary(t *testing.T) {
	// FindBinary should find agyswitch in PATH or candidate paths
	binPath, err := FindBinary("agyswitch")
	if err != nil {
		t.Fatalf("expected to find agyswitch, got error: %v", err)
	}
	if binPath == "" {
		t.Fatalf("expected non-empty path for agyswitch")
	}
}

