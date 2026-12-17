package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

// resolveEditor returns the command and arguments for `e` edit by checking
// $VISUAL, $EDITOR, and the fallback "vi". It returns ok=false when the
// resolved executable is not found in PATH so the TUI never suspends only to
// fail with an executable-not-found error.
func resolveEditor() ([]string, bool) {
	editor := strings.TrimSpace(os.Getenv("VISUAL"))
	if editor == "" {
		editor = strings.TrimSpace(os.Getenv("EDITOR"))
	}
	if editor == "" {
		editor = "vi"
	}
	fields := strings.Fields(editor)
	if len(fields) == 0 {
		return nil, false
	}
	if _, err := exec.LookPath(fields[0]); err != nil {
		return nil, false
	}
	return fields, true
}

func (m *Model) editCmd() tea.Cmd {
	fields, ok := resolveEditor()
	m.canEdit = ok
	if !ok {
		return nil
	}
	t := m.target()
	tab, ok := m.currentTab(t)
	if !ok || tab.path == "" || tab.deletion {
		return nil
	}
	args := append(fields, tab.path)
	c := exec.Command(args[0], args[1:]...) //nolint:gosec // user-chosen editor
	return tea.ExecProcess(c, func(err error) tea.Msg { return editorDoneMsg{err} })
}

// View renders the UI.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = "lazyopenspec - " + filepath.Base(m.root)
	return v
}
