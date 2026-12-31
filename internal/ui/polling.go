package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/olegbilovus/lazyopenspec/internal/spec"
)

// DefaultPollInterval is the cadence for the active session with no recent activity.
const DefaultPollInterval = 400 * time.Millisecond

const (
	burstPollInterval       = 150 * time.Millisecond
	burstPollWindow         = 1200 * time.Millisecond
	focusedProbeInterval    = 100 * time.Millisecond
	focusedProbeLimit       = 4
	backgroundScanWorkers   = 2
	quietBackgroundInterval = 750 * time.Millisecond
)

type fileProbe struct {
	snapshot  *spec.Snapshot
	sessionID int
	paths     []string
}

type focusedPollMsg struct {
	sessionID int
	snapshot  *spec.Snapshot
}

type backgroundPollMsg time.Time

func (m Model) pollCmd() tea.Cmd {
	return tea.Tick(m.opts.Interval, func(t time.Time) tea.Msg { return pollMsg(t) })
}

func (m Model) backgroundPollTimers() []tea.Cmd {
	if !m.adaptivePoll || len(m.sessions) < 2 {
		return nil
	}
	// Give the active scan a head start, then offer two staggered dispatches.
	tick := func(at time.Time) tea.Msg { return backgroundPollMsg(at) }
	return []tea.Cmd{tea.Tick(m.opts.Interval/4, tick), tea.Tick(3*m.opts.Interval/4, tick)}
}

func (m Model) pollBackground(now time.Time) tea.Cmd {
	var next *sessionState
	best := 0
	for _, s := range m.sessions {
		if s == m.sessionState || s.scanning || s.burstScheduled && !s.reloadPending {
			continue
		}
		priority := s.backgroundScanPriority(now)
		if priority != 0 && (next == nil || priority > best || priority == best && s.scanAt.Before(next.scanAt)) {
			next, best = s, priority
		}
	}
	if next == nil {
		return nil
	}
	return m.loadCmd(next, false)
}

func (s *sessionState) backgroundScanPriority(now time.Time) int {
	switch {
	case s.reloadPending, s.scanRequested:
		return 3
	case s.snap == nil:
		return 2
	case now.Sub(s.scanAt) >= quietBackgroundInterval:
		return 1
	default:
		return 0
	}
}

func (m Model) focusedProbeCmd() tea.Cmd {
	probe := m.focusedProbe()
	if probe.snapshot == nil {
		return nil
	}
	deadline := time.Now().Add(m.opts.Interval)
	slot := m.probeSlot
	return func() tea.Msg {
		// A slow filesystem can block stat. Keep at most one probe in flight
		// and run it independently of the regular poll timer.
		select {
		case slot <- struct{}{}:
			defer func() { <-slot }()
		default:
			return nil
		}
		for time.Until(deadline) > focusedProbeInterval {
			time.Sleep(focusedProbeInterval)
			if !time.Now().Before(deadline) {
				break
			}
			if probe.snapshot.WatchedFilesChanged(probe.paths) {
				if time.Now().Before(deadline) {
					return focusedPollMsg{probe.sessionID, probe.snapshot}
				}
				break
			}
		}
		return nil // No UI update or redraw for an unchanged probe.
	}
}

func (m Model) focusedProbe() fileProbe {
	if !m.adaptivePoll || m.fromActivity {
		return fileProbe{}
	}
	t := m.target()
	if !t.ok {
		return fileProbe{}
	}
	want := m.tabs[t.key()]
	if t.panel == panelSpecs {
		path := t.spec.Path
		for _, delta := range m.pendingDeltas(t.spec.ID) {
			if delta.key == want {
				path = delta.path
				break
			}
		}
		return m.fileSession(path).probeFiles([]string{path})
	}
	owner := m.fileSession(t.change.Dir)
	paths := make([]string, 0, min(focusedProbeLimit, len(t.change.Artifacts)+1))
	if t.change.MetaFile != nil && want == t.change.MetaFile.Name {
		paths = append(paths, t.change.MetaFile.Path)
	}
	for _, a := range t.change.Artifacts {
		if a.Rel == want && len(paths) < focusedProbeLimit {
			paths = append(paths, a.Path)
			break
		}
	}
	for _, a := range t.change.Artifacts {
		if len(paths) == focusedProbeLimit {
			break
		}
		if a.Rel != want {
			paths = append(paths, a.Path)
		}
	}
	return owner.probeFiles(paths)
}

func (s *sessionState) probeFiles(paths []string) fileProbe {
	if s.burstScheduled || s.loadFailed || len(paths) == 0 {
		return fileProbe{}
	}
	return fileProbe{snapshot: s.snap, sessionID: s.id, paths: paths}
}

func (m Model) burstPollCmd(s *sessionState, startedAt, now time.Time) tea.Cmd {
	if !m.adaptivePoll || s.burstScheduled || s.lastActivityAt.IsZero() {
		return nil
	}
	// Account for scan time so the interval is measured between scan starts.
	delay := max(time.Millisecond, burstPollInterval-now.Sub(startedAt))
	if !now.Add(delay).Before(s.lastActivityAt.Add(burstPollWindow)) {
		return nil
	}
	s.burstScheduled = true
	id := s.id
	return tea.Tick(delay, func(time.Time) tea.Msg { return burstPollMsg{sessionID: id} })
}
