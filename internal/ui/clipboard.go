package ui

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

const (
	clipboardTimeout = time.Second
	copyNoticeTTL    = 2 * time.Second
)

// copyToClipboardCmd writes text to the clipboard via OSC 52 (for SSH, tmux,
// and modern terminals) and best-effort native OS clipboard utilities.
func copyToClipboardCmd(text string) tea.Cmd {
	return tea.Batch(tea.SetClipboard(text), writeNativeClipboardCmd(text))
}

func writeNativeClipboardCmd(text string) tea.Cmd {
	return func() tea.Msg {
		writeNativeClipboard(text)
		return nil
	}
}

func writeNativeClipboard(text string) {
	switch runtime.GOOS {
	case "windows":
		runClipboardCmd("clip", nil, encodeUTF16LEWithBOM(text))
	case "darwin":
		runClipboardCmd("pbcopy", nil, []byte(text))
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" && runClipboardCmd("wl-copy", nil, []byte(text)) {
			return
		}
		if runClipboardCmd("xclip", []string{"-selection", "clipboard"}, []byte(text)) {
			return
		}
		runClipboardCmd("xsel", []string{"--clipboard", "--input"}, []byte(text))
	}
}

func runClipboardCmd(name string, args []string, data []byte) bool {
	if _, err := exec.LookPath(name); err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), clipboardTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdin = bytes.NewReader(data)
	// Leave Stdout and Stderr nil so background clipboard owners (wl-copy, xclip)
	// do not hold open pipes and block Wait until the timeout.
	return cmd.Run() == nil
}

// encodeUTF16LEWithBOM encodes s as UTF-16LE prefixed with a BOM so Windows
// clip.exe populates CF_UNICODETEXT without code-page mangling.
func encodeUTF16LEWithBOM(s string) []byte {
	units := utf16.Encode([]rune(s))
	buf := make([]byte, 2+len(units)*2)
	buf[0], buf[1] = 0xFF, 0xFE
	for i, u := range units {
		binary.LittleEndian.PutUint16(buf[2+i*2:], u)
	}
	return buf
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
