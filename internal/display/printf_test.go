//go:build unix

package display_test

import (
	"strings"
	"testing"
	"time"
)

func TestPrintfAfterReadlineRedisplaysPromptExactlyOnce(t *testing.T) {
	c := startConsole(t, consoleConfig{
		prompt:     "> ",
		cols:       80,
		rows:       24,
		postPrintf: "OUT1\\nOUT2",
	})

	c.waitForScreen("> ")
	c.send("abc\r")
	c.waitForScreen("OUT1")
	c.waitForScreen("OUT2")

	screen := c.waitUntil(func(screen string) bool {
		return strings.Contains(screen, "OUT2") && strings.Contains(screen, "\n> ")
	})

	if strings.Count(screen, "\n> ") != 1 {
		t.Fatalf("expected exactly one rendered prompt after Printf, got %d:\n%s", strings.Count(screen, "\n> "), screen)
	}

	if strings.Contains(screen, "OUT1\n> \nOUT2") || strings.Contains(screen, "OUT1\r\n> \r\nOUT2") {
		t.Fatalf("prompt was injected between logged lines:\n%s", screen)
	}

	time.Sleep(25 * time.Millisecond)
}
