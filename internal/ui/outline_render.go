package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// outlineRows uses a separate metadata render so markers never enter displayed
// content, selection, or link handling. OSC hyperlinks have zero display width.
func (r *mdRenderer) outlineRows(path string, mod time.Time, src string, width int, th theme, kind markdownDocKind, entries []spec.OutlineEntry, method ansi.Method) map[int]int {
	wanted := make(map[int]bool, len(entries))
	for _, e := range entries {
		wanted[e.Line] = true
	}
	lines := strings.Split(src, "\n")
	for i, line := range lines {
		if !wanted[i+1] {
			continue
		}
		pos := 0
		for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
			pos++
		}
		if pos < len(line) && line[pos] == '#' {
			for pos < len(line) && line[pos] == '#' {
				pos++
			}
		}
		if pos < len(line) && (line[pos] == '-' || line[pos] == '*' || line[pos] == '+') {
			pos++
		}
		for pos < len(line) && (line[pos] == ' ' || line[pos] == '\t') {
			pos++
		}
		marker := fmt.Sprintf("[\u200b](toc://%d)", i+1)
		lines[i] = line[:pos] + marker + line[pos:]
	}
	marked := r.render(path+"|outline", mod, strings.Join(lines, "\n"), width, th, kind)
	rows := make(map[int]int, len(entries))
	row := 0
	var state byte
	for len(marked) > 0 {
		seq, _, n, next := method.DecodeSequenceInString(marked, state, nil)
		if n == 0 {
			break
		}
		marked, state = marked[n:], next
		if seq == "\n" {
			row++
			continue
		}
		if strings.HasPrefix(seq, "\x1b]8;") {
			body := strings.TrimSuffix(strings.TrimSuffix(seq[4:], "\x1b\\"), "\a")
			_, target, _ := strings.Cut(body, ";")
			if number, ok := strings.CutPrefix(target, "toc://"); ok {
				if line, err := strconv.Atoi(number); err == nil {
					rows[line] = row
				}
			}
		}
	}
	return rows
}
