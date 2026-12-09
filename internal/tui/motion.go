package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/config"
)

const (
	revealInterval = 65 * time.Millisecond
	chromeInterval = 250 * time.Millisecond
)

type motionTick struct{ generation uint64 }

type navMotion struct {
	powerPending                          bool
	apertureFrame, pageFrame, chromeFrame int
	interval                              time.Duration
	generation                            uint64
}

type motionOrigin struct {
	view            string
	picker, enabled bool
}

func (m *Model) chromeVisible() bool {
	if !m.motionEnabled() || m.coverOpen || m.busy || m.searching || m.help || m.appearanceOpen || m.focus || !m.canDisplay() {
		return false
	}
	switch m.view {
	case "artists", "albums", "artist", "queue":
		return true
	}
	return false
}

func (n *navMotion) stopTimer() {
	n.generation++
	n.interval = 0
}

func (n *navMotion) clearReveal() { n.apertureFrame, n.pageFrame = 0, 0 }

func (n *navMotion) startAperture() {
	n.stopTimer()
	n.powerPending = false
	n.apertureFrame, n.pageFrame, n.chromeFrame = 1, 0, 0
}

func (n *navMotion) startPage() {
	n.stopTimer()
	n.apertureFrame, n.pageFrame = 0, 1
}

// A single clock runs at the rate needed by the visible effect. Timers that
// outlive a canceled page or a palette change cannot advance the next one.
func (m *Model) updateMotion(before motionOrigin, msg tea.Msg, cmd tea.Cmd) tea.Cmd {
	n := &m.motion
	switch v := msg.(type) {
	case motionTick:
		if v.generation != n.generation || n.interval == 0 {
			return cmd
		}
		n.interval = 0
		switch {
		case n.apertureFrame > 0:
			n.apertureFrame++
			if n.apertureFrame >= apertureFrames {
				n.apertureFrame = 0
			}
		case n.pageFrame > 0:
			n.pageFrame++
			if n.pageFrame >= pageFrames {
				n.pageFrame = 0
			}
		default:
			n.chromeFrame++
		}
	case tea.KeyPressMsg, tea.MouseClickMsg, tea.MouseWheelMsg, tea.PasteMsg:
		// update() has already applied this input; skipping never consumes it.
		n.clearReveal()
		n.powerPending = false
	}

	enabled := m.motionEnabled() && m.canDisplay()
	switch {
	case !enabled:
		n.clearReveal()
	case m.appearanceOpen:
		if pickerLayout(m.width, m.height).preview && (!before.picker || !before.enabled) {
			n.startPage()
		}
	case m.coverOpen || m.busy || m.help || m.searching || m.view == "settings":
		n.clearReveal()
	case before.picker && m.previousAppearance.Theme != config.HackerTheme:
		n.startAperture()
	default:
		if loaded, ok := msg.(resultMsg); ok && loaded.id == m.navID && loaded.err == nil {
			switch {
			case n.powerPending:
				n.startAperture()
			case m.count() > 0 && (m.view == "album" || m.view == "artist" && before.view != "album"):
				n.startPage()
			}
		}
	}

	var delay time.Duration
	switch {
	case enabled && (n.apertureFrame > 0 || n.pageFrame > 0):
		delay = revealInterval
	case m.chromeVisible():
		delay = chromeInterval
	}
	if n.interval == delay {
		return cmd
	}
	n.stopTimer()
	if delay == 0 {
		return cmd
	}
	n.interval = delay
	gen := n.generation
	return tea.Batch(cmd, tea.Tick(delay, func(time.Time) tea.Msg { return motionTick{gen} }))
}
