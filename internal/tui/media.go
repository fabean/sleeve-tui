package tui

import (
	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/media"
)

// DesktopPlayer routes hardware controls independently of the focused TUI input.
// All reads and writes to the listening session stay on Bubble Tea's update loop.
type DesktopPlayer struct {
	*Model
	Controls *media.Server
	pending  []media.Command
}

func (d *DesktopPlayer) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if command, ok := msg.(media.Command); ok {
		d.pending = append(d.pending, command)
	} else {
		_, cmd = d.Model.Update(msg)
	}
	// Pause and resume close/open mpv asynchronously. Preserve media key order
	// when the next key arrives while the decoder is still changing state.
	for len(d.pending) > 0 && !d.loading {
		command := d.pending[0]
		d.pending = d.pending[1:]
		cmd = d.syncCover(tea.Batch(cmd, d.remote(command)))
	}
	if d.Controls != nil {
		d.Controls.Publish(d.MediaState())
	}
	return d, cmd
}

func (m *Model) MediaState() media.State {
	s := media.State{Status: "Stopped", Volume: m.volume, Position: int64(m.position * 1_000_000)}
	if m.queueIndex < 0 || m.queueIndex >= len(m.queue) {
		return s
	}
	song := m.queue[m.queueIndex]
	s.Track = media.Track{
		ID: song.ID, Title: song.Title, Artist: song.Artist, Album: song.Album,
		Duration: song.Duration, Index: m.queueIndex,
	}
	s.CanNext = m.queueIndex+1 < len(m.queue)
	s.CanPrevious = m.queueIndex > 0
	// Publish the paused state with its final playhead once mpv has stopped.
	if m.paused && !m.loading {
		s.Status = "Paused"
	} else if m.playing {
		s.Status = "Playing"
	}
	return s
}

func (m *Model) remote(command media.Command) tea.Cmd {
	switch command.Action {
	case "Quit":
		return tea.Quit
	case "Volume":
		return m.setVolume(command.Volume)
	}
	if m.queueIndex < 0 {
		return nil
	}
	switch command.Action {
	case "Play":
		if !m.playing || m.paused {
			return m.togglePlayback()
		}
	case "Pause":
		if m.playing && !m.paused {
			return m.togglePlayback()
		}
	case "PlayPause":
		return m.togglePlayback()
	case "Stop":
		if m.playing || m.paused {
			return m.stopPlayback()
		}
	case "Next", "Previous":
		next := m.queueIndex + 1
		if command.Action == "Previous" {
			next = m.queueIndex - 1
		}
		if next < 0 || next >= len(m.queue) {
			return nil
		}
		if m.playing && !m.paused {
			return m.playIndex(next)
		}
		m.queueIndex = next
		m.position = 0
		m.visual.reset()
	}
	return nil
}

func (m *Model) setVolume(value int) tea.Cmd {
	m.volume = min(100, max(0, value))
	if !m.playing || m.paused {
		return nil
	}
	engine, volume := m.player, m.volume
	return func() tea.Msg { return controlMsg{err: engine.Volume(volume)} }
}

func (m *Model) stopPlayback() tea.Cmd {
	m.visual.reset()
	m.playing = false
	m.paused = false
	m.loading = true
	m.position = 0
	m.generation++
	m.status = "Stopped"
	engine, generation := m.player, m.generation
	return func() tea.Msg { return pauseMsg{generation: generation, err: engine.Stop()} }
}

func (m *Model) togglePlayback() tea.Cmd {
	if m.paused {
		return m.playAt(m.queueIndex, m.position)
	}
	if !m.playing {
		if m.queueIndex >= 0 {
			return m.playIndex(m.queueIndex)
		}
		return m.playSelection(false)
	}
	m.paused = true
	m.loading = true
	engine, generation, position := m.player, m.generation, m.position
	return func() tea.Msg {
		pos, err := engine.Position()
		if err == nil {
			position = pos
		}
		stopErr := engine.Stop()
		return pauseMsg{generation: generation, position: position, err: stopErr}
	}
}
