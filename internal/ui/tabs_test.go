package ui

import (
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/olegbilovus/lazyopenspec/internal/gitx"
)

func TestHeaderRow4TabClicksAndOverflow(t *testing.T) {
	// Fixture change 0: add-csv-export-filters has proposal.md, tasks.md, specs/data-export/spec.md.
	for _, tc := range []struct {
		name   string
		w, h   int
		zoomed bool
	}{
		{"landscape", 140, 40, false},
		{"portrait", 80, 62, false},
		{"zoomed", 140, 40, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fixtureModel(t, tc.w, tc.h)
			if tc.zoomed {
				m = step(t, m, key("z"))
			}
			// Enable diff mode to ensure clicking tabs preserves diffMode.
			m = step(t, m, key("d"))
			g := m.geometry()
			w, _ := m.mainInner()
			rendered, hits := m.tabBarLayout(m.target(), w)
			if len(hits) < 3 {
				t.Fatalf("expected >=3 tab hits, got %+v (bar: %q)", hits, ansi.Strip(rendered))
			}

			// Click the delta tab (specs/data-export/spec.md).
			deltaHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == "specs/data-export/spec.md" })
			if deltaHitIdx < 0 {
				t.Fatalf("missing delta hit in %+v", hits)
			}
			h := hits[deltaHitIdx]
			m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + h.x0, Y: g.main.y + 4, Button: tea.MouseLeft})
			if m.focus != panelMain {
				t.Errorf("focus = %v, want panelMain", m.focus)
			}
			if m.sel.dragging {
				t.Error("tab click should not start text drag selection")
			}
			if !m.diffMode {
				t.Error("tab click should preserve diffMode")
			}
			if cur, ok := m.currentTab(m.target()); !ok || cur.key != "specs/data-export/spec.md" {
				t.Errorf("currentTab = %q, want specs/data-export/spec.md", cur.key)
			}

			// Click back to proposal.md.
			propHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.tabKey == "proposal.md" })
			if propHitIdx < 0 {
				t.Fatalf("missing proposal.md hit in %+v", hits)
			}
			ph := hits[propHitIdx]
			m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + ph.x0, Y: g.main.y + 4, Button: tea.MouseLeft})
			if cur, ok := m.currentTab(m.target()); !ok || cur.key != "proposal.md" {
				t.Errorf("currentTab = %q, want proposal.md", cur.key)
			}
		})
	}

	t.Run("overflow arrows cycle hidden tabs", func(t *testing.T) {
		// Select harden-session-security (4 artifacts: proposal, design, tasks, delta) on a narrow pane.
		m := fixtureModel(t, 60, 25)
		for range len(m.changes()) {
			if m.target().change.ID == "harden-session-security" {
				break
			}
			m = step(t, m, key("j"))
		}
		if m.target().change.ID != "harden-session-security" {
			t.Fatal("could not select harden-session-security")
		}
		g := m.geometry()
		w, _ := m.mainInner()
		_, hits := m.tabBarLayout(m.target(), w)
		rightIdx := slices.IndexFunc(hits, func(h headerHit) bool { return h.delta == 1 })
		if rightIdx < 0 {
			t.Fatalf("expected right overflow arrow on narrow pane (w=%d), hits=%+v", w, hits)
		}
		curBefore, _ := m.currentTab(m.target())
		rh := hits[rightIdx]
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + rh.x0, Y: g.main.y + 4, Button: tea.MouseLeft})
		curAfter, _ := m.currentTab(m.target())
		if curAfter.key == curBefore.key {
			t.Errorf("clicking right overflow arrow did not cycle tab (stayed on %q)", curAfter.key)
		}
	})
}

func TestHeaderRow4MouseWheelCyclesTabs(t *testing.T) {
	m := fixtureModel(t, 120, 30)
	g := m.geometry()
	firstTab, _ := m.currentTab(m.target())
	yBefore := m.vp.YOffset()

	// Wheel down on Row 4 cycles to next tab without scrolling viewport.
	m = step(t, m, tea.MouseWheelMsg{X: g.main.x + 5, Y: g.main.y + 4, Button: tea.MouseWheelDown})
	secondTab, _ := m.currentTab(m.target())
	if secondTab.key == firstTab.key {
		t.Fatalf("wheel down on tab bar did not advance tab (still %q)", firstTab.key)
	}
	if m.vp.YOffset() != yBefore {
		t.Errorf("wheel on tab bar scrolled viewport from %d to %d", yBefore, m.vp.YOffset())
	}

	// Wheel up returns to first tab.
	m = step(t, m, tea.MouseWheelMsg{X: g.main.x + 5, Y: g.main.y + 4, Button: tea.MouseWheelUp})
	backTab, _ := m.currentTab(m.target())
	if backTab.key != firstTab.key {
		t.Errorf("wheel up on tab bar = %q, want %q", backTab.key, firstTab.key)
	}
}

func TestHeaderRow3ChipsAndPendingDeltaClicks(t *testing.T) {
	t.Run("change status chips open files, cycle deltas, and ignore missing chips", func(t *testing.T) {
		// add-task-search has proposal.md + 2 delta specs (search, task-management), no design/tasks.
		m := fixtureModel(t, 140, 40)
		for range len(m.changes()) {
			if m.target().change.ID == "add-task-search" {
				break
			}
			m = step(t, m, key("j"))
		}
		if m.target().change.ID != "add-task-search" {
			t.Fatal("could not select add-task-search")
		}
		g := m.geometry()
		w, _ := m.mainInner()
		line3, hits := m.changeHeaderRow3(m.target().change, w)
		plain := ansi.Strip(line3)
		if !strings.Contains(plain, "✓ proposal") || !strings.Contains(plain, "○ design") || !strings.Contains(plain, "✓ specs") {
			t.Fatalf("unexpected row 3: %q", plain)
		}
		// Only proposal and specs should have hits (design and tasks are missing).
		if len(hits) != 2 {
			t.Fatalf("expected 2 clickable chips (proposal, specs), got %+v", hits)
		}

		// Click "✓ specs" -> opens first delta tab (specs/search/spec.md).
		specHit := hits[1]
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + specHit.x0, Y: g.main.y + 3, Button: tea.MouseLeft})
		cur1, _ := m.currentTab(m.target())
		if cur1.key != "specs/search/spec.md" {
			t.Fatalf("first click on specs chip = %q, want specs/search/spec.md", cur1.key)
		}
		// Click "✓ specs" again -> cycles to second delta tab (specs/task-management/spec.md).
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + specHit.x0, Y: g.main.y + 3, Button: tea.MouseLeft})
		cur2, _ := m.currentTab(m.target())
		if cur2.key != "specs/task-management/spec.md" {
			t.Fatalf("second click on specs chip = %q, want specs/task-management/spec.md", cur2.key)
		}

		// Click missing "○ design" area -> leaves current tab unchanged.
		designCol := strings.Index(plain, "○ design")
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + designCol, Y: g.main.y + 3, Button: tea.MouseLeft})
		if cur, _ := m.currentTab(m.target()); cur.key != "specs/task-management/spec.md" {
			t.Errorf("clicking missing design chip changed tab to %q", cur.key)
		}

		// Click "✓ proposal" -> returns to proposal.md.
		propHit := hits[0]
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + propHit.x0, Y: g.main.y + 3, Button: tea.MouseLeft})
		if cur, _ := m.currentTab(m.target()); cur.key != "proposal.md" {
			t.Errorf("clicking proposal chip = %q, want proposal.md", cur.key)
		}
	})

	t.Run("spec row 3 pending delta click opens delta tab", func(t *testing.T) {
		m := fixtureModel(t, 140, 40)
		m = step(t, m, key("2")) // Specs starts with config
		m = step(t, m, key("j")) // data-export has pending delta
		g := m.geometry()
		w, _ := m.mainInner()
		_, hits := m.specHeaderRow3(m.target().spec, w)
		if len(hits) != 1 || hits[0].tabKey != "Δ add-csv-export-filters" {
			t.Fatalf("expected 1 pending delta hit, got %+v", hits)
		}
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[0].x0, Y: g.main.y + 3, Button: tea.MouseLeft})
		if cur, _ := m.currentTab(m.target()); cur.key != "Δ add-csv-export-filters" {
			t.Errorf("after clicking pending delta, tab = %q, want Δ add-csv-export-filters", cur.key)
		}
	})

	t.Run("clicking tab clears Activity historical version view", func(t *testing.T) {
		m := fixtureModel(t, 140, 40)
		m = step(t, m, key("4")) // focus Activity -> activates seeded v1 (fromActivity = true)
		if !m.fromActivity {
			t.Fatal("expected fromActivity == true after focusing Activity")
		}
		g := m.geometry()
		w, _ := m.mainInner()
		_, hits := m.tabBarLayout(m.target(), w)
		if len(hits) == 0 {
			t.Fatal("expected tab hits")
		}
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + hits[0].x0, Y: g.main.y + 4, Button: tea.MouseLeft})
		if m.fromActivity {
			t.Error("clicking header tab should clear fromActivity")
		}
	})
}

func TestConfigTabAndLiveEdit(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", exe)
	m := fixtureModel(t, 120, 20)
	m = step(t, m, key("2"))
	next := cloneSnapshot(m.snap)
	c := *next.Config
	c.Content = strings.Repeat("arbitrary: [bad\n", 80)
	c.ModTime = c.ModTime.Add(time.Second)
	next.Config = &c
	m = step(t, m, loadedMsg{snap: next})
	tb, ok := m.currentTab(m.target())
	if !ok || tb.path != c.Path || tb.key != c.Name || len(m.tabsFor(m.target())) != 1 {
		t.Fatalf("tab: %+v", tb)
	}
	if m.editCmd() == nil {
		t.Fatal("editor command missing")
	}
	if len(m.problemsFor(m.target())) != 0 {
		t.Fatal("config gained validation problems")
	}
	if !strings.Contains(ansi.Strip(strings.Join(m.specHeader(m.target().spec, 100), "\n")), "config.yaml") {
		t.Fatal("header missing config name")
	}
	m.vp.SetYOffset(5)
	newer := cloneSnapshot(next)
	c2 := c
	c2.Content += "edited\n"
	c2.ModTime = c2.ModTime.Add(time.Second)
	newer.Config = &c2
	m = step(t, m, loadedMsg{snap: newer})
	if m.vp.YOffset() != 5 {
		t.Fatalf("scroll offset = %d", m.vp.YOffset())
	}
	m = step(t, m, gitMsg{sessionID: m.id, status: gitx.Status{IsRepo: true, Dirty: map[string]string{tb.path: " M"}}})
	m = step(t, m, key("d"))
	if !m.diffMode {
		t.Fatal("diff not enabled")
	}
}
