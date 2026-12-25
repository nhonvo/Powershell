package shellgen

import (
	"strings"
	"testing"
)

func TestGenerateZsh(t *testing.T) {
	out := GenerateZsh()
	if len(out) == 0 {
		t.Fatal("expected non-empty zsh script")
	}

	requiredSnippets := []string{
		"export PATH=\"$HOME/.local/bin:$PATH\"",
		"alias agybot=\"$HOME/.local/bin/agybot\"",
		"alias agyswitch=\"$HOME/.local/bin/agyswitch\"",
		"alias agyterm=\"$HOME/.local/bin/agyterm\"",
		"alias agyx=\"$HOME/.local/bin/agyx\"",
		"alias agyport=\"$HOME/.local/bin/agyport\"",
		"alias dk=\"docker ps\"",
		"http://127.0.0.1:3200",
		"proj() {",
		"dclean() {",
	}

	for _, s := range requiredSnippets {
		if !strings.Contains(out, s) {
			t.Errorf("expected zsh script to contain '%s'", s)
		}
	}

	retiredBins := []string{"agymobile", "agydocker", "agyproj", "agyollama", "agyreview", "agygit"}
	for _, retired := range retiredBins {
		if strings.Contains(out, retired) {
			t.Errorf("expected zsh script NOT to contain retired binary '%s'", retired)
		}
	}
}

func TestGeneratePowerShell(t *testing.T) {
	out := GeneratePowerShell()
	if len(out) == 0 {
		t.Fatal("expected non-empty powershell script")
	}

	requiredSnippets := []string{
		"$suiteAppNames = @(\"agybot\", \"agyswitch\", \"agyterm\", \"agyx\", \"agyport\")",
		"Set-Alias -Name 'agys' -Value 'agyswitch' -Force",
		"http://127.0.0.1:3200",
		"function proj {",
		"function dclean {",
	}

	for _, s := range requiredSnippets {
		if !strings.Contains(out, s) {
			t.Errorf("expected powershell script to contain '%s'", s)
		}
	}

	retiredBins := []string{"agymobile", "agydocker", "agyproj", "agyollama", "agyreview", "agygit"}
	for _, retired := range retiredBins {
		if strings.Contains(out, retired) {
			t.Errorf("expected powershell script NOT to contain retired binary '%s'", retired)
		}
	}
}
