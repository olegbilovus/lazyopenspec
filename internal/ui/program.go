package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// NewProgramModel keeps the rendered frame across messages that only update
// polling bookkeeping. Timer ticks redraw when a visible time cue changes.
func NewProgramModel(opts Options) tea.Model {
	return programModel{model: New(opts)}
}

type programModel struct {
	model    Model
	frame    tea.View
	hasFrame bool
	frameAt  time.Time
	timing   frameTiming
}

type redrawMode int

const (
	redrawNone redrawMode = iota
	redrawClock
	redrawAll
)

type frameTiming struct{ next time.Time }

func (m programModel) Init() tea.Cmd { return m.model.Init() }

func (m programModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	next, cmd, redraw := m.model.update(msg)
	m.model = next
	if !m.hasFrame || redraw == redrawAll || redraw == redrawClock && m.clockChanged(next.now) {
		m.timing = frameTiming{}
		next.frameTiming = &m.timing
		m.frame = next.View()
		m.frameAt = next.now
		m.hasFrame = true
	}
	return m, cmd
}

func (m programModel) clockChanged(now time.Time) bool {
	return now.Before(m.frameAt) || !m.timing.next.IsZero() && !now.Before(m.timing.next)
}

func (m programModel) View() tea.View {
	if m.hasFrame {
		return m.frame
	}
	return m.model.View()
}
