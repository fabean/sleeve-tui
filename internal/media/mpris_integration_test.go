//go:build integration

package media

import (
	"bufio"
	"os/exec"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

func TestSessionBusTransportAndMetadata(t *testing.T) {
	daemon := exec.CommandContext(t.Context(), "dbus-daemon", "--session", "--nofork", "--print-address=1")
	stdout, err := daemon.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = daemon.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { daemon.Process.Kill(); daemon.Wait() })
	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		t.Fatal("test bus did not publish its address")
	}
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", scanner.Text())

	commands := make(chan Command, 4)
	initial := State{Status: "Stopped", Volume: 70}
	s, err := New(t.Context(), initial, func(c Command) { commands <- c })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	controller, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { controller.Close() })
	object := controller.Object(root+".sleeve_tui", path)
	track := Track{ID: "id/with spaces", Title: "Still Water", Artist: "Aster Vale", Album: "Half-Light", Duration: 30}
	s.Publish(State{Track: track, Status: "Playing", CanNext: true})
	status, err := object.GetProperty(player + ".PlaybackStatus")
	if err != nil || status.Value() != "Playing" {
		t.Fatalf("status: %v, %v", status, err)
	}
	data, err := object.GetProperty(player + ".Metadata")
	if err != nil {
		t.Fatal(err)
	}
	fields := data.Value().(map[string]dbus.Variant)
	id := fields["mpris:trackid"].Value().(dbus.ObjectPath)
	if !id.IsValid() || fields["xesam:title"].Value() != track.Title || fields["mpris:length"].Value() != int64(30000000) {
		t.Fatalf("incorrect public metadata: %v", fields)
	}
	if _, ok := fields["xesam:url"]; ok {
		t.Error("stream URL published to bus")
	}
	if _, ok := fields["mpris:artUrl"]; ok {
		t.Error("artwork URL published to bus")
	}
	for _, action := range []string{"Pause", "Play", "PlayPause", "Stop", "Next", "Previous"} {
		if err := object.Call(player+"."+action, 0).Err; err != nil {
			t.Fatal(err)
		}
		select {
		case c := <-commands:
			if c.Action != action {
				t.Errorf("command = %q, want %q", c.Action, action)
			}
		case <-time.After(time.Second):
			t.Fatal("transport command did not reach player")
		}
	}
	if err := object.SetProperty(player+".Volume", dbus.MakeVariant(.23)); err != nil {
		t.Fatal(err)
	}
	if got := <-commands; got.Action != "Volume" || got.Volume != 23 {
		t.Fatalf("volume command: %+v", got)
	}
}
