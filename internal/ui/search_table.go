package ui

import (
	"github.com/charmbracelet/x/ansi"
	"github.com/rivo/uniseg"
	"strings"
	"unicode"
)

func tableSeparators(line string, wm ansi.Method) []int {
	var cols []int
	for i, r := range line {
		if r == '│' {
			cols = append(cols, cellWidth(line[:i], wm))
		}
	}
	return cols
}

type searchTableRow struct {
	columns    [][]searchCell
	separators []searchCell
}

// mapSearchTable associates each unwrapped cell with the corresponding
// rendered rows, validating every cell before accepting a row boundary.
func mapSearchTable(text []rune, lines []string, wm ansi.Method, positions []docPos, widths []int, valid []bool) bool {
	clear(valid)
	sourceLines := strings.Split(string(text), "\n")
	screenLines := make([]string, len(lines))
	for i, line := range lines {
		screenLines[i] = ansi.Strip(line)
	}
	sourceMask, screenMask := tableLineMask(sourceLines), tableLineMask(screenLines)
	var source, display []searchTableRow
	start := 0
	for row, line := range sourceLines {
		runes := []rune(line)
		if sourceMask[row] && strings.ContainsRune(line, '│') {
			source = append(source, searchTableCells(runes, 0, start, wm))
		}
		start += len(runes) + 1
	}
	for row, line := range screenLines {
		if screenMask[row] && strings.ContainsRune(line, '│') {
			display = append(display, searchTableCells([]rune(line), row, -1, wm))
		}
	}
	if len(source) == 0 || len(display) == 0 {
		return false
	}
	if !mapSearchOutsideTables(sourceLines, screenLines, sourceMask, screenMask, wm, positions, widths, valid) {
		return false
	}
	at := 0
	for _, src := range source {
		if at >= len(display) {
			return false
		}
		lengths := make([]int, len(src.columns))
		first := true
		for {
			if at >= len(display) || len(display[at].columns) != len(src.columns) {
				return false
			}
			dst := display[at]
			at++
			if first {
				if len(src.separators) != len(dst.separators) {
					return false
				}
				for i, c := range src.separators {
					idx := c.pos.col
					positions[idx] = dst.separators[i].pos
					widths[idx] = dst.separators[i].width
					valid[idx] = true
				}
				first = false
			}
			for col, chars := range dst.columns {
				for _, c := range chars {
					n := lengths[col]
					if n >= len(src.columns[col]) || src.columns[col][n].r != c.r {
						return false
					}
					idx := src.columns[col][n].pos.col
					positions[idx] = c.pos
					widths[idx] = c.width
					valid[idx] = true
					lengths[col]++
				}
			}
			complete := true
			for col, n := range lengths {
				if n != len(src.columns[col]) {
					complete = false
					break
				}
			}
			if complete {
				break
			}
		}
	}
	return true
}
func searchTableCells(line []rune, row, offset int, wm ansi.Method) searchTableRow {
	columns := [][]searchCell{{}}
	var separators []searchCell
	col := 0
	// Grapheme clusters keep combined characters aligned with terminal cells.
	graphemes := uniseg.NewGraphemes(string(line))
	index := 0
	for graphemes.Next() {
		cluster := graphemes.Str()
		width := cellWidth(cluster, wm)
		for _, r := range cluster {
			if r == '│' {
				c := searchCell{r: r, pos: docPos{row, col}, width: width}
				if offset >= 0 {
					c.pos.col = offset + index
				}
				separators = append(separators, c)
				columns = append(columns, nil)
			} else if !unicode.IsSpace(r) && !searchDecoration(r) {
				columns[len(columns)-1] = append(columns[len(columns)-1], searchCell{r: r, pos: docPos{row, col}, width: width})
				if offset >= 0 {
					columns[len(columns)-1][len(columns[len(columns)-1])-1].pos.col = offset + index
				}
			}
			index++
		}
		col += width
	}
	return searchTableRow{columns: columns, separators: separators}
}

// tableLineMask recognizes rendered table blocks by their header separator,
// rather than treating an ordinary vertical bar as a table.
func tableLineMask(lines []string) []bool {
	mask := make([]bool, len(lines))
	for i, line := range lines {
		if i == 0 || !strings.ContainsRune(line, '┼') || !strings.ContainsRune(line, '─') || !strings.ContainsRune(lines[i-1], '│') {
			continue
		}
		mask[i-1], mask[i] = true, true
		for j := i + 1; j < len(lines) && strings.ContainsRune(lines[j], '│'); j++ {
			mask[j] = true
		}
	}
	return mask
}

func mapSearchOutsideTables(source, screen []string, sourceMask, screenMask []bool, wm ansi.Method, positions []docPos, widths []int, valid []bool) bool {
	var cells []searchCell
	for row, line := range screen {
		if screenMask[row] {
			continue
		}
		col := 0
		gr := uniseg.NewGraphemes(line)
		for gr.Next() {
			cluster := gr.Str()
			w := cellWidth(cluster, wm)
			for _, r := range cluster {
				if !unicode.IsSpace(r) {
					cells = append(cells, searchCell{r: r, pos: docPos{row, col}, width: w})
				}
			}
			col += w
		}
	}
	index, j := 0, 0
	for row, line := range source {
		for _, r := range line {
			if !sourceMask[row] && !unicode.IsSpace(r) {
				if j >= len(cells) || cells[j].r != r {
					return false
				}
				positions[index] = cells[j].pos
				widths[index] = cells[j].width
				valid[index] = true
				j++
			}
			index++
		}
		index++
	}
	return true
}

// searchLayoutPositions excludes table rules and separators, which change
// with width and do not belong to the displayed cell text.
func searchLayoutPositions(text string) []bool {
	lines := strings.Split(text, "\n")
	mask := tableLineMask(lines)
	excluded := make([]bool, len([]rune(text)))
	index := 0
	for row, line := range lines {
		rule := mask[row] && strings.ContainsRune(line, '┼') && strings.ContainsRune(line, '─')
		for _, r := range line {
			if rule || mask[row] && r == '│' {
				excluded[index] = true
			}
			index++
		}
		if index < len(excluded) {
			index++
		}
	}
	return excluded
}
