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
	"github.com/olegbilovus/lazyopenspec/internal/spec"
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

	t.Run("overflow arrows jump directly to first hidden tab", func(t *testing.T) {
		// Build a 6-tab change so multiple tabs fit on screen while others remain hidden behind ›.
		m := fixtureModel(t, 76, 25)
		next := cloneSnapshot(m.snap)
		now := time.Now()
		next.Changes[0].Artifacts = []spec.Artifact{
			{Rel: "proposal.md", Path: "/tmp/proposal.md", Kind: spec.KindProposal, ModTime: now, Content: "# Proposal\n"},
			{Rel: "design.md", Path: "/tmp/design.md", Kind: spec.KindDesign, ModTime: now, Content: "# Design\n"},
			{Rel: "tasks.md", Path: "/tmp/tasks.md", Kind: spec.KindTasks, ModTime: now, Content: "# Tasks\n"},
			{Rel: "specs/auth/spec.md", Path: "/tmp/auth.md", Kind: spec.KindDelta, ModTime: now, Content: "# Auth\n"},
			{Rel: "specs/billing/spec.md", Path: "/tmp/billing.md", Kind: spec.KindDelta, ModTime: now, Content: "# Billing\n"},
			{Rel: "specs/search/spec.md", Path: "/tmp/search.md", Kind: spec.KindDelta, ModTime: now, Content: "# Search\n"},
		}
		m = step(t, m, loadedMsg{snap: next})

		tabs := m.tabsFor(m.target())
		if len(tabs) < 6 {
			t.Fatalf("expected >=6 tabs, got %d", len(tabs))
		}
		g := m.geometry()
		w, _ := m.mainInner()

		// Find a tab-bar width where lo == 0, hi >= 2 (so tabs[hi] != tabs[1]), and hi < len(tabs).
		rendered, hits := m.tabBarLayout(m.target(), w)
		plain := ansi.Strip(rendered)
		rightIdx := strings.Index(plain, "›")
		if rightIdx < 0 {
			t.Fatalf("expected › overflow arrow on width %d: %q", w, plain)
		}
		rightCol := ansi.StringWidth(plain[:rightIdx])
		rightHitIdx := slices.IndexFunc(hits, func(h headerHit) bool { return rightCol >= h.x0 && rightCol < h.x1 })
		if rightHitIdx < 0 {
			t.Fatalf("missing hit for › at col %d in %+v", rightCol, hits)
		}
		// Number of visible tabs before › equals rightHitIdx (since lo == 0, no ‹ hit precedes them).
		hi := rightHitIdx
		if hi < 2 || hi >= len(tabs) {
			t.Fatalf("test premise: expected 2 <= hi < %d, got hi=%d (bar=%q hits=%+v)", len(tabs), hi, plain, hits)
		}
		rh := hits[rightHitIdx]
		if rh.tabKey != tabs[hi].key || rh.tabKey == tabs[1].key {
			t.Fatalf("› hit targets %q, want first hidden right tab %q (not %q)", rh.tabKey, tabs[hi].key, tabs[1].key)
		}

		// Clicking › once jumps straight to tabs[hi] and shifts the visible window right (revealing ‹).
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + rh.x0, Y: g.main.y + 4, Button: tea.MouseLeft})
		curAfterRight, _ := m.currentTab(m.target())
		if curAfterRight.key != tabs[hi].key {
			t.Fatalf("clicking › activated %q, want %q", curAfterRight.key, tabs[hi].key)
		}
		renderedAfterRight, hitsAfterRight := m.tabBarLayout(m.target(), w)
		plainAfterRight := ansi.Strip(renderedAfterRight)
		if !strings.Contains(plainAfterRight, "‹") {
			t.Fatalf("expected ‹ overflow arrow after shifting right, got %q", plainAfterRight)
		}
		if len(hitsAfterRight) < 2 {
			t.Fatalf("expected hits after shifting right, got %+v", hitsAfterRight)
		}
		// Compute lo from the first visible tab hit (index 1, right after the ‹ hit at index 0).
		lo := slices.IndexFunc(tabs, func(tb tab) bool { return tb.key == hitsAfterRight[1].tabKey })
		if lo <= 0 {
			t.Fatalf("expected lo > 0 after shifting right, got lo=%d (hits=%+v)", lo, hitsAfterRight)
		}
		lh := hitsAfterRight[0]
		if lh.tabKey != tabs[lo-1].key {
			t.Fatalf("‹ hit targets %q, want first hidden left tab %q", lh.tabKey, tabs[lo-1].key)
		}

		// Clicking ‹ once jumps straight to tabs[lo-1] and shifts the visible window left.
		m = step(t, m, tea.MouseClickMsg{X: g.main.x + 1 + lh.x0, Y: g.main.y + 4, Button: tea.MouseLeft})
		curAfterLeft, _ := m.currentTab(m.target())
		if curAfterLeft.key != tabs[lo-1].key {
			t.Fatalf("clicking ‹ activated %q, want %q", curAfterLeft.key, tabs[lo-1].key)
		}

		// Reset to tab 0 and verify mouse wheel scroll still steps one tab at a time (to tabs[1], not tabs[hi]).
		m.tabs[m.target().key()] = tabs[0].key
		m = step(t, m, tea.MouseWheelMsg{X: g.main.x + 5, Y: g.main.y + 4, Button: tea.MouseWheelDown})
		curAfterWheel, _ := m.currentTab(m.target())
		if curAfterWheel.key != tabs[1].key {
			t.Errorf("wheel down from tab 0 activated %q, want %q (single-tab step)", curAfterWheel.key, tabs[1].key)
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
