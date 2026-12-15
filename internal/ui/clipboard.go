package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

const (
	clipboardTimeout = time.Second
	copyNoticeTTL    = 2 * time.Second
)

// copyToClipboardCmd writes text to the clipboard via OSC 52 (for SSH, tmux,
// and modern terminals) and a best-effort native clipboard write.
func copyToClipboardCmd(text string) tea.Cmd {
	return tea.Batch(tea.SetClipboard(text), writeNativeClipboardCmd(text))
}

func writeNativeClipboardCmd(text string) tea.Cmd {
	return func() tea.Msg {
		writeNativeClipboard(text)
		return nil
	}
}

func copyFeedback(text string) string {
	lines := strings.Count(text, "\n") + 1
	if lines > 1 {
		return fmt.Sprintf("Copied %d lines", lines)
	}
	n := utf8.RuneCountInString(text)
	if n == 1 {
		return "Copied 1 char"
	}
	return fmt.Sprintf("Copied %d chars", n)
}
