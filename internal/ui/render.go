package ui

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

const oledBlackBgSGR = "\x1b[48;2;0;0;0m"

func (m Model) render() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	g := m.geometry()
	main := m.renderMain(g.main, m.detailLayoutFor(g))
	var body string
	if m.zoom {
		body = main
	} else if g.compactLists {
		body = m.renderCompactLists(g) + main
	} else {
		panels := make([]string, 0, numLists)
		for p := range panelID(numLists) {
			if r := g.panels[p]; r.h > 0 {
				panels = append(panels, m.renderPanel(p, r))
			}
		}
		side := joinVertical(panels...)
		if g.portrait {
			body = joinVertical(side, main)
		} else {
			body = joinHorizontal(side, main, g.main.x, m.widthMethod)
		}
	}
	switch {
	case m.search.open:
		r := m.searchRect()
		body = overlayAt(body, m.renderSearch(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w, m.widthMethod)
	case m.showLinks:
		r := m.linkModalRect()
		body = overlayAt(body, m.renderLinkPicker(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w, m.widthMethod)
	case m.showThemes:
		r := m.themeModalRect()
		body = overlayAt(body, m.renderThemesOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w, m.widthMethod)
	case m.showSessions:
		r := m.sessionModalRect()
		body = overlayAt(body, m.renderSessionsOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w, m.widthMethod)
	case m.showHelp:
		r := m.helpModalRect()
		body = overlayAt(body, m.renderHelpOverlay(r), g.body.w, g.body.h, r.x-g.body.x, r.y-g.body.y, r.w, m.widthMethod)
	}

	lines := strings.Split(m.renderHeader()+"\n"+body, "\n")
	if len(lines) > m.height-footerRows {
		lines = lines[:max(m.height-footerRows, 0)]
	}
	for len(lines) < m.height-footerRows {
		lines = append(lines, "")
	}
	lines = append(lines, m.renderFooter())
	for i, l := range lines {
		l = truncateWidth(l, m.width, "", m.widthMethod)
		if m.oledBlack {
			l = applyBlackBackground(l, m.width, m.widthMethod)
		}
		lines[i] = l
	}
	return strings.Join(lines, "\n")
}

// applyBlackBackground paints a pure #000000 background across every cell that
// uses the terminal's default background (including trailing padding up to
// width), while leaving explicit surface backgrounds intact.
func applyBlackBackground(line string, width int, wm ansi.Method) string {
	if width <= 0 {
		return ""
	}
	var out strings.Builder
	out.Grow(len(line) + width + 32)
	out.WriteString(oledBlackBgSGR)

	hasExplicitBg := false
	visW := 0
	var state byte
	rem := line
	for len(rem) > 0 {
		seq, w, n, next := wm.DecodeSequenceInString(rem, state, nil)
		if n == 0 {
			break
		}
		rem, state = rem[n:], next
		visW += w
		if isSGRSequence(seq) {
			clearedBg, explicitBg := inspectSGRBackground(seq[2 : len(seq)-1])
			out.WriteString(seq)
			switch {
			case explicitBg:
				hasExplicitBg = true
			case clearedBg:
				hasExplicitBg = false
				out.WriteString(oledBlackBgSGR)
			}
			continue
		}
		out.WriteString(seq)
	}
	if pad := width - visW; pad > 0 {
		if hasExplicitBg {
			out.WriteString(oledBlackBgSGR)
		}
		out.WriteString(strings.Repeat(" ", pad))
	}
	out.WriteString("\x1b[0m")
	return out.String()
}

// inspectSGRBackground inspects the parameter body of an SGR sequence (between
// "\x1b[" and "m") and reports whether its final background effect clears back
// to the default background (0, "", 49) or sets an explicit background
// (40..47, 100..107, 48). Extended color sequences (38/48/58) skip their
// payload parameters so RGB channel bytes like 0 or 49 are never misinterpreted.
func inspectSGRBackground(inner string) (clearedBg, explicitBg bool) {
	if inner == "" {
		return true, false
	}
	for i := 0; i < len(inner); i++ {
		c := inner[i]
		if (c < '0' || c > '9') && c != ';' && c != ':' {
			return false, false
		}
	}
	parts := strings.Split(inner, ";")
	for i := 0; i < len(parts); i++ {
		tok := parts[i]
		if head, _, hasColon := strings.Cut(tok, ":"); hasColon {
			switch head {
			case "48":
				explicitBg, clearedBg = true, false
			case "38", "58":
				// Foreground / underline extended color with colon subparams.
			case "", "0", "49":
				clearedBg, explicitBg = true, false
			}
			continue
		}
		if tok == "" {
			clearedBg, explicitBg = true, false
			continue
		}
		code, err := strconv.Atoi(tok)
		if err != nil {
			continue
		}
		switch {
		case code == 0 || code == 49:
			clearedBg, explicitBg = true, false
		case (code >= 40 && code <= 47) || (code >= 100 && code <= 107):
			explicitBg, clearedBg = true, false
		case code == 38 || code == 58:
			i += skipExtendedColorParams(parts, i)
		case code == 48:
			explicitBg, clearedBg = true, false
			i += skipExtendedColorParams(parts, i)
		}
	}
	return clearedBg, explicitBg
}

// skipExtendedColorParams returns how many additional semicolon-separated
// tokens belong to an extended color command (38, 48, or 58) starting at parts[i].
func skipExtendedColorParams(parts []string, i int) int {
	if i+1 >= len(parts) {
		return 0
	}
	switch parts[i+1] {
	case "5":
		return min(2, len(parts)-1-i)
	case "2":
		return min(4, len(parts)-1-i)
	default:
		return 0
	}
}
