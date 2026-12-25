package view

import (
	"bytes"
	"strings"
	"testing"
)

func TestCockpit_PrintStatus(t *testing.T) {
	app := NewCockpitApp()
	var buf bytes.Buffer
	app.PrintStatus(&buf)
	out := buf.String()
	if !strings.Contains(out, "AGYX") {
		t.Errorf("expected AGYX in output, got %s", out)
	}
	if !strings.Contains(out, "http://127.0.0.1:3200") {
		t.Errorf("expected DevTools Studio URL in output, got %s", out)
	}
}

func TestCockpit_Render(t *testing.T) {
	app := NewCockpitApp()

	app.ActiveTab = 0 // Switch
	app.Render()
	if tool := app.getActiveToolBinary(); tool != "agyswitch" {
		t.Errorf("expected active tool 'agyswitch', got %s", tool)
	}

	app.ActiveTab = 1 // Bot
	app.Render()
	if tool := app.getActiveToolBinary(); tool != "agybot" {
		t.Errorf("expected active tool 'agybot', got %s", tool)
	}

	app.ActiveTab = 2 // Ports
	app.Render()
	if tool := app.getActiveToolBinary(); tool != "agyport" {
		t.Errorf("expected active tool 'agyport', got %s", tool)
	}

	app.ActiveTab = 3 // Tools drawer
	expectedSubTools := []string{"agyport", "agyterm", "agybot", "aws"}
	for idx, expected := range expectedSubTools {
		app.ToolSubIndex = idx
		app.Render()
		if tool := app.getActiveToolBinary(); tool != expected {
			t.Errorf("for ToolSubIndex %d expected active tool '%s', got %s", idx, expected, tool)
		}
	}
}
