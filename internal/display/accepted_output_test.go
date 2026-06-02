//go:build unix

package display_test

import (
	"strings"
	"testing"
)

func TestPrintAcceptedfDoesNotInjectPromptIntoOutput(t *testing.T) {
	c := startConsole(t, consoleConfig{
		prompt:       "> ",
		cols:         80,
		rows:         24,
		postAccepted: "OUT1\\nOUT2",
	})

	c.waitForScreen("> ")
	c.send("abc\r")
	screen := c.waitForScreen("OUT2")

	if strings.Contains(screen, "OUT1\n> \nOUT2") || strings.Contains(screen, "OUT1\r\n> \r\nOUT2") {
		t.Fatalf("prompt was injected between accepted output lines:\n%s", screen)
	}
}

func TestPrintAcceptedfLeavesNextPromptVisible(t *testing.T) {
	c := startConsole(t, consoleConfig{
		prompt:       "> ",
		cols:         80,
		rows:         24,
		postAccepted: "OUT1\\nOUT2",
		secondRead:   true,
	})

	c.waitForScreen("> ")
	c.send("abc\r")
	screen := c.waitUntil(func(screen string) bool {
		return strings.Contains(screen, "OUT2") && strings.Contains(screen, "\n> ")
	})

	if strings.Count(screen, "\n> ") != 1 {
		t.Fatalf("expected next prompt to be visible exactly once, got %d:\n%s", strings.Count(screen, "\n> "), screen)
	}

	if strings.Contains(screen, "[LINE2:") {
		t.Fatalf("second readline should still be waiting for input:\n%s", screen)
	}
}
