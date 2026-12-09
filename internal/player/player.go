package player

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

type Event struct {
	Generation int
	Reason     string
}
type reply struct {
	ID     int             `json:"request_id"`
	Error  string          `json:"error"`
	Data   json.RawMessage `json:"data"`
	Event  string          `json:"event"`
	Entry  int             `json:"playlist_entry_id"`
	Reason string          `json:"reason"`
}
type Player struct {
	ctx        context.Context
	startMu    sync.Mutex
	mu         sync.Mutex
	writeMu    sync.Mutex
	conn       net.Conn
	cmd        *exec.Cmd
	done       chan struct{}
	nextID     int
	generation int
	stopping   bool
	pending    map[int]chan reply
	events     chan Event
	visual     VisualFrame
	visualAt   time.Time
}

func New(ctx context.Context) *Player {
	return &Player{ctx: ctx, pending: map[int]chan reply{}, events: make(chan Event, 8)}
}
func (p *Player) Events() <-chan Event { return p.events }
func (p *Player) start() error {
	p.startMu.Lock()
	defer p.startMu.Unlock()
	p.mu.Lock()
	running := p.conn != nil
	p.mu.Unlock()
	if running {
		return nil
	}
	binary, err := exec.LookPath("mpv")
	if err != nil {
		return errors.New("mpv is missing; install it to play music")
	}
	directory, err := os.MkdirTemp("", "sleeve-tui-mpv-")
	if err != nil {
		return fmt.Errorf("create player socket directory: %w", err)
	}
	socket := filepath.Join(directory, "ipc")
	// Disable video, scripts and large default caches; credentials travel over private IPC, never argv.
	cmd := exec.CommandContext(p.ctx, binary,
		"--no-config", "--load-scripts=no", "--no-terminal", "--idle=yes", "--vid=no",
		"--cache=no", "--demuxer-max-bytes=256KiB", "--demuxer-max-back-bytes=0",
		"--demuxer-readahead-secs=0.3", "--audio-buffer=0.15", "--ytdl=no", "--osc=no",
		"--msg-level=all=no", "--input-ipc-server="+socket,
		"--load-auto-profiles=no", "--load-commands=no", "--load-console=no",
		"--load-context-menu=no", "--load-positioning=no", "--load-select=no",
		"--load-stats-overlay=no", "--audio-display=no", "--vo=null",
	)
	// mpv writes only the audio analysis records to stdout; interactive and
	// diagnostic output is disabled above.
	measurements, err := cmd.StdoutPipe()
	if err != nil {
		os.RemoveAll(directory)
		return fmt.Errorf("open audio analysis pipe: %w", err)
	}
	cmd.Stderr = io.Discard
	if err := cmd.Start(); err != nil {
		os.RemoveAll(directory)
		return fmt.Errorf("start audio decoder: %w", err)
	}
	done := make(chan struct{})
	go func() {
		p.readVisuals(measurements)
		// Exit diagnostics are intentionally not forwarded: mpv can include authenticated URLs.
		cmd.Wait()
		os.RemoveAll(directory)
		close(done)
	}()
	var conn net.Conn
	deadline := time.NewTimer(3 * time.Second)
	defer deadline.Stop()
	retry := time.NewTicker(15 * time.Millisecond)
	defer retry.Stop()
	for conn == nil {
		conn, err = net.Dial("unix", socket)
		if err == nil {
			break
		}
		select {
		case <-done:
			return errors.New("audio decoder could not start")
		case <-p.ctx.Done():
			return p.ctx.Err()
		case <-deadline.C:
			cmd.Process.Kill()
			<-done
			return errors.New("audio decoder did not open its control socket")
		case <-retry.C:
		}
	}
	p.mu.Lock()
	p.conn = conn
	p.cmd = cmd
	p.done = done
	p.stopping = false
	p.mu.Unlock()
	go p.read(conn)
	return nil
}
func (p *Player) read(conn net.Conn) {
	entries := map[int]int{}
	scanner := bufio.NewScanner(conn)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		var r reply
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			continue
		}
		p.mu.Lock()
		if r.ID != 0 {
			ch := p.pending[r.ID]
			delete(p.pending, r.ID)
			if ch != nil {
				ch <- r
			}
		}
		if r.Event == "start-file" {
			entries[r.Entry] = p.generation
		}
		p.mu.Unlock()
		if r.Event == "end-file" {
			generation := entries[r.Entry]
			delete(entries, r.Entry)
			select {
			case p.events <- Event{Generation: generation, Reason: r.Reason}:
			case <-p.ctx.Done():
				return
			}
		}
	}
	// Closing the read side is cleanup; control requests are failed below rather than logging stream URLs.
	conn.Close()
	p.mu.Lock()
	unexpected := p.conn == conn && !p.stopping
	generation := p.generation
	if p.conn == conn {
		p.conn = nil
		for id, ch := range p.pending {
			close(ch)
			delete(p.pending, id)
		}
	}
	p.mu.Unlock()
	if unexpected && p.ctx.Err() == nil {
		select {
		case p.events <- Event{Generation: generation, Reason: "error"}:
		case <-p.ctx.Done():
		}
	}

}
func (p *Player) call(command []any) (json.RawMessage, error) {
	p.mu.Lock()
	conn := p.conn
	if conn == nil {
		p.mu.Unlock()
		return nil, errors.New("audio decoder is not running")
	}
	p.nextID++
	id := p.nextID
	replies := make(chan reply, 1)
	p.pending[id] = replies
	p.mu.Unlock()
	defer func() { p.mu.Lock(); delete(p.pending, id); p.mu.Unlock() }()
	request := struct {
		Command []any `json:"command"`
		ID      int   `json:"request_id"`
	}{Command: command, ID: id}
	p.writeMu.Lock()
	conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	err := json.NewEncoder(conn).Encode(request)
	p.writeMu.Unlock()
	if err != nil {
		return nil, errors.New("audio decoder connection closed")
	}
	timer := time.NewTimer(3 * time.Second)
	defer timer.Stop()
	select {
	case r, ok := <-replies:
		if !ok {
			return nil, errors.New("audio decoder exited")
		}
		if r.Error != "success" {
			return nil, errors.New("audio decoder rejected the control command")
		}
		return r.Data, nil
	case <-timer.C:
		return nil, errors.New("audio decoder control timed out")
	case <-p.ctx.Done():
		return nil, p.ctx.Err()
	}
}
func (p *Player) Load(source string, generation int) error {
	return p.LoadAt(source, generation, 0)
}
func (p *Player) LoadAt(source string, generation int, seconds float64) error {
	if err := p.start(); err != nil {
		return err
	}
	p.mu.Lock()
	p.generation = generation
	p.visual = VisualFrame{}
	p.mu.Unlock()
	options := map[string]string{"af": visualFilter(generation)}
	if seconds > 0 {
		options["start"] = fmt.Sprintf("%.3f", seconds)
	}
	if _, err := p.call([]any{"loadfile", source, "replace", -1, options}); err != nil {
		return err
	}
	_, err := p.call([]any{"set_property", "pause", false})
	return err
}
func (p *Player) Pause(paused bool) error {
	_, err := p.call([]any{"set_property", "pause", paused})
	return err
}
func (p *Player) SeekTo(seconds float64) error {
	_, err := p.call([]any{"seek", seconds, "absolute+exact"})
	return err
}
func (p *Player) Volume(value int) error {
	_, err := p.call([]any{"set_property", "volume", min(100, max(0, value))})
	return err
}
func (p *Player) Position() (float64, error) {
	raw, err := p.call([]any{"get_property", "time-pos"})
	if err != nil {
		return 0, err
	}
	var seconds float64
	if err := json.Unmarshal(raw, &seconds); err != nil {
		return 0, errors.New("audio decoder has no playback position yet")
	}
	return seconds, nil
}
func (p *Player) PID() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil {
		return 0
	}
	return p.cmd.Process.Pid
}
func (p *Player) Stop() error {
	p.startMu.Lock()
	defer p.startMu.Unlock()
	p.mu.Lock()
	cmd, done, conn := p.cmd, p.done, p.conn
	p.stopping = true
	p.mu.Unlock()
	if cmd == nil {
		return nil
	}
	if conn != nil {
		p.call([]any{"quit"})
		conn.Close()
	}
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-done:
	case <-timer.C:
		cmd.Process.Kill()
		<-done
	}
	p.mu.Lock()
	if p.cmd == cmd {
		p.cmd = nil
		p.conn = nil
	}
	p.mu.Unlock()
	return nil
}
