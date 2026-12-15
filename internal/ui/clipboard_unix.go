//go:build !windows

package ui

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"runtime"
)

func writeNativeClipboard(text string) {
	data := []byte(text)
	if runtime.GOOS == "darwin" {
		runClipboardCmd("pbcopy", nil, data)
		return
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" && runClipboardCmd("wl-copy", nil, data) {
		return
	}
	if runClipboardCmd("xclip", []string{"-selection", "clipboard"}, data) {
		return
	}
	runClipboardCmd("xsel", []string{"--clipboard", "--input"}, data)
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
