package ui

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *Model) handleLinkClick(msg tea.MouseClickMsg) (bool, tea.Cmd) {
	mouse := msg.Mouse()
	if mouse.Button != tea.MouseLeft || m.search.open || mouse.Mod&tea.ModCtrl == 0 || m.showHelp || m.showThemes || m.showSessions || !m.mainViewportRect().contains(mouse.X, mouse.Y) {
		return false, nil
	}
	pos := m.screenToDocPos(mouse.X, mouse.Y)
	for _, span := range m.docLinks {
		if span.line == pos.line && pos.col >= span.start && pos.col < span.end {
			return true, m.openMarkdownLink(span.target)
		}
	}
	return false, nil
}

func (m *Model) openMarkdownLink(destination string) tea.Cmd {
	target, web, err := resolveLinkTarget(m.docSource, destination)
	if err != nil {
		m.err = err
		return nil
	}
	if web {
		name, args := browserArgs(target)
		if m.linkBrowser != nil {
			return m.linkBrowser(name, args)
		}
		return func() tea.Msg {
			err := exec.Command(name, args...).Run()
			if err != nil {
				err = fmt.Errorf("open browser: %w", err)
			}
			return editorDoneMsg{err}
		}
	}
	fields, ok := resolveEditor()
	if !ok {
		m.err = fmt.Errorf("editor executable not found")
		return nil
	}
	if m.linkEditor != nil {
		return m.linkEditor(append(fields, target))
	}
	cmd := exec.Command(fields[0], append(fields[1:], target)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return editorDoneMsg{err} })
}

// linkSpan describes a half-open range of cells in rendered document content.
type linkSpan struct {
	line, start, end int
	target           string
}

// resolveLinkTarget classifies a destination without invoking a shell or handler.
func resolveLinkTarget(source, destination string) (string, bool, error) {
	pathText, volume := destination, ""
	if runtime.GOOS == "windows" && filepath.IsAbs(destination) {
		volume = filepath.VolumeName(destination)
		pathText = filepath.ToSlash(destination[len(volume):])
	}
	u, err := url.Parse(pathText)
	if err != nil {
		return "", false, fmt.Errorf("invalid link: %w", err)
	}
	if u.Scheme == "http" || u.Scheme == "https" {
		if u.Host == "" {
			return "", false, fmt.Errorf("invalid web link: missing host")
		}
		return destination, true, nil
	}
	if u.Scheme != "" || u.Host != "" || u.Fragment != "" || u.RawQuery != "" || u.Path == "" {
		return "", false, fmt.Errorf("unsupported link: %s", destination)
	}
	path := volume + filepath.FromSlash(u.Path)
	if !filepath.IsAbs(path) {
		path = filepath.Join(filepath.Dir(source), path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", false, fmt.Errorf("open link %q: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return "", false, fmt.Errorf("link target is not a regular file: %s", path)
	}
	return path, false, nil
}

func browserOpener(goos string) string {
	switch goos {
	case "darwin":
		return "open"
	case "windows":
		return "rundll32"
	default:
		return "xdg-open"
	}
}

func browserArgs(target string) (string, []string) {
	if runtime.GOOS == "windows" {
		return browserOpener(runtime.GOOS), []string{"url.dll,FileProtocolHandler", target}
	}
	return browserOpener(runtime.GOOS), []string{target}
}

// renderedLinkSpans reads the OSC 8 markers produced by Glamour after wrapping.
// It uses the same width method as the viewport so hit testing matches display.
func renderedLinkSpans(content string, method ansi.Method) []linkSpan {
	var spans []linkSpan
	var state byte
	var target string
	line, col := 0, 0
	for len(content) > 0 {
		seq, width, n, next := method.DecodeSequenceInString(content, state, nil)
		if n == 0 {
			break
		}
		content, state = content[n:], next
		if strings.HasPrefix(seq, "\x1b]8;") {
			body := strings.TrimSuffix(strings.TrimSuffix(seq[4:], "\x1b\\"), "\a")
			_, target, _ = strings.Cut(body, ";")
			continue
		}
		if seq == "\n" {
			line, col = line+1, 0
			continue
		}
		if target != "" && width > 0 {
			last := len(spans) - 1
			if last >= 0 && spans[last].line == line && spans[last].end == col && spans[last].target == target {
				spans[last].end += width
			} else {
				spans = append(spans, linkSpan{line, col, col + width, target})
			}
		}
		col += width
	}
	return spans
}

// removeLinkMarkers prevents terminals from activating OSC 8 links themselves.
// Activation must go through the viewer to resolve paths and open on its host.
func removeLinkMarkers(content string, method ansi.Method) string {
	var out strings.Builder
	var state byte
	for len(content) > 0 {
		seq, _, n, next := method.DecodeSequenceInString(content, state, nil)
		if n == 0 {
			break
		}
		content, state = content[n:], next
		if !strings.HasPrefix(seq, "\x1b]8;") {
			out.WriteString(seq)
		}
	}
	return out.String()
}
