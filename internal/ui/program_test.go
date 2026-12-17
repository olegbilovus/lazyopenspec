package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

func TestProgramReusesFrameUntilVisibleTimeChanges(t *testing.T) {
	m := New(Options{Root: t.TempDir()})
	m = step(t, m, loadedMsg{sessionID: m.id, snap: &spec.Snapshot{Exists: true}})
	m.lastSeen = m.now
	start := m.now
	viewer := programModel{model: m}
	send := func(msg tea.Msg) {
		t.Helper()
		next, _ := viewer.Update(msg)
		viewer = next.(programModel)
	}
	send(tea.WindowSizeMsg{Width: 160, Height: 45})
	initial := viewer.View().Content
	send(loadedMsg{sessionID: m.id, snap: m.snap})
	send(pollMsg(start.Add(500 * time.Millisecond)))
	if viewer.View().Content != initial || !viewer.frameAt.Equal(start) || !viewer.model.scanning {
		t.Fatal("an idle poll should start a scan and reuse the last frame")
	}
	send(loadedMsg{sessionID: m.id, snap: m.snap})
	if viewer.model.scanning || !viewer.frameAt.Equal(start) {
		t.Fatal("an unchanged scan should clear the in-flight flag and reuse the frame")
	}
	send(pollMsg(start.Add(2 * time.Second)))
	if !strings.Contains(ansi.Strip(viewer.View().Content), "last edit 2s ago") {
		t.Fatal("the idle poll did not redraw at the visible age boundary")
	}
}

func TestProgramRedrawsWhenAnIdlePollExpiresTheCopyNotice(t *testing.T) {
	m := fixtureModel(t, 160, 45)
	m.copyNotice = "Copied sample"
	m.copyUntil = m.now.Add(time.Second)
	initial, _ := (programModel{model: m}).Update(tea.WindowSizeMsg{Width: 160, Height: 45})
	if !strings.Contains(ansi.Strip(initial.View().Content), m.copyNotice) {
		t.Fatal("expected the initial frame to display the copy notice")
	}
	next, _ := initial.Update(pollMsg(m.copyUntil))
	if strings.Contains(ansi.Strip(next.View().Content), m.copyNotice) {
		t.Fatal("a poll reused the frame after the copy notice expired")
	}
}
