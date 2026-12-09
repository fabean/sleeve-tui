// Package media exposes Sleeve's transport to desktop media keys over MPRIS.
package media

import (
	"context"
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"sync"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/introspect"
	"github.com/godbus/dbus/v5/prop"
)

const (
	root   = "org.mpris.MediaPlayer2"
	player = root + ".Player"
	path   = dbus.ObjectPath("/org/mpris/MediaPlayer2")
)

type Command struct {
	Action string
	Volume int
}

type Track struct {
	ID, Title, Artist, Album string
	Duration                 int
	Index                    int
}

type State struct {
	Track                Track
	Status               string
	Position             int64 // microseconds
	Volume               int   // percent
	CanNext, CanPrevious bool
}

type Server struct {
	conn  *dbus.Conn
	send  func(Command)
	mu    sync.RWMutex
	state State
}

func New(ctx context.Context, state State, send func(Command)) (*Server, error) {
	// A standalone SSH/console session should never launch a session bus.
	bus, err := dbus.SessionBusPrivateNoAutoStartup(dbus.WithContext(ctx))
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			bus.Close()
		}
	}()
	if err = bus.Auth(nil); err != nil {
		return nil, err
	}
	if err = bus.Hello(); err != nil {
		return nil, err
	}

	srv := &Server{conn: bus, state: state, send: send}
	api := &playerAPI{send: send}
	app := &rootAPI{send: send}
	node := &introspect.Node{Name: string(path), Interfaces: []introspect.Interface{prop.IntrospectData}}
	for name, obj := range map[string]any{root: app, player: api} {
		// Keep the MPRIS method name on the wire without implying io.Seeker in Go.
		aliases := map[string]string{"SeekOffset": "Seek"}
		if err = bus.ExportWithMap(obj, aliases, path, name); err != nil {
			return nil, err
		}
		iface := introspect.Interface{Name: name, Methods: introspect.Methods(obj)}
		for i, method := range iface.Methods {
			if wireName, ok := aliases[method.Name]; ok {
				iface.Methods[i].Name = wireName
			}
		}
		for k, v := range properties(name, state) {
			p := introspect.Property{Name: k, Type: v.Signature().String(), Access: "read"}
			if name == player && (k == "Volume" || k == "Rate") {
				p.Access = "readwrite"
			}
			iface.Properties = append(iface.Properties, p)
		}
		node.Interfaces = append(node.Interfaces, iface)
	}
	if err = bus.Export(&propertiesAPI{srv}, path, "org.freedesktop.DBus.Properties"); err != nil {
		return nil, err
	}
	if err = bus.Export(introspect.NewIntrospectable(node), path, "org.freedesktop.DBus.Introspectable"); err != nil {
		return nil, err
	}
	name := root + ".sleeve_tui"
	reply, err := bus.RequestName(name, dbus.NameFlagDoNotQueue)
	if err == nil && reply != dbus.RequestNameReplyPrimaryOwner {
		reply, err = bus.RequestName(fmt.Sprintf("%s.instance%d", name, os.Getpid()), dbus.NameFlagDoNotQueue)
	}
	if err != nil {
		return nil, err
	}
	if reply != dbus.RequestNameReplyPrimaryOwner {
		return nil, fmt.Errorf("media player name is taken")
	}
	ok = true
	return srv, nil
}

func (s *Server) Close() error { return s.conn.Close() }

func (s *Server) Publish(next State) {
	s.mu.Lock()
	prev := s.state
	s.state = next
	s.mu.Unlock()
	// Position is polled by controllers. In particular, keep visualizer redraws
	// and ordinary clock ticks off the session bus.
	prev.Position = next.Position
	if prev == next {
		return
	}
	before, after := properties(player, prev), properties(player, next)
	changed := map[string]dbus.Variant{}
	for k, v := range after {
		if !reflect.DeepEqual(v, before[k]) {
			changed[k] = v
		}
	}
	if len(changed) > 0 {
		_ = s.conn.Emit(path, "org.freedesktop.DBus.Properties.PropertiesChanged", player, changed, []string{})
	}
}

func metadata(t Track) map[string]dbus.Variant {
	data := map[string]dbus.Variant{}
	if t.ID == "" {
		return data
	}
	// Hash opaque library IDs into valid object paths. Never publish stream URLs.
	id := dbus.ObjectPath(fmt.Sprintf("%s/track/%x_%d", path, sha256.Sum256([]byte(t.ID)), t.Index))
	data["mpris:trackid"] = dbus.MakeVariant(id)
	data["mpris:length"] = dbus.MakeVariant(int64(t.Duration) * 1_000_000)
	data["xesam:title"] = dbus.MakeVariant(strings.ReplaceAll(t.Title, "\x00", ""))
	data["xesam:artist"] = dbus.MakeVariant([]string{strings.ReplaceAll(t.Artist, "\x00", "")})
	data["xesam:album"] = dbus.MakeVariant(strings.ReplaceAll(t.Album, "\x00", ""))
	return data
}

func properties(iface string, state State) map[string]dbus.Variant {
	v := dbus.MakeVariant
	switch iface {
	case root:
		return map[string]dbus.Variant{
			"Identity": v("Sleeve TUI"), "DesktopEntry": v("sleeve-tui"),
			"CanQuit": v(true), "CanRaise": v(false), "HasTrackList": v(false),
			"SupportedUriSchemes": v([]string{}), "SupportedMimeTypes": v([]string{}),
		}
	case player:
		return map[string]dbus.Variant{
			"PlaybackStatus": v(state.Status), "Metadata": v(metadata(state.Track)),
			"Volume": v(float64(state.Volume) / 100), "Position": v(state.Position),
			"Rate": v(1.0), "MinimumRate": v(1.0), "MaximumRate": v(1.0),
			"CanPlay": v(state.Track.ID != ""), "CanPause": v(state.Track.ID != ""),
			"CanGoNext": v(state.CanNext), "CanGoPrevious": v(state.CanPrevious),
			"CanSeek": v(false), "CanControl": v(true),
		}
	}
	return nil
}

type propertiesAPI struct{ server *Server }

func (p *propertiesAPI) GetAll(iface string) (map[string]dbus.Variant, *dbus.Error) {
	p.server.mu.RLock()
	state := p.server.state
	p.server.mu.RUnlock()
	values := properties(iface, state)
	if values == nil {
		return nil, prop.ErrIfaceNotFound
	}
	return values, nil
}

func (p *propertiesAPI) Get(iface, key string) (dbus.Variant, *dbus.Error) {
	values, e := p.GetAll(iface)
	if e != nil {
		return dbus.Variant{}, e
	}
	v, ok := values[key]
	if !ok {
		return dbus.Variant{}, prop.ErrPropNotFound
	}
	return v, nil
}

func (p *propertiesAPI) Set(iface, key string, variant dbus.Variant) *dbus.Error {
	if _, err := p.Get(iface, key); err != nil {
		return err
	}
	if iface != player || (key != "Volume" && key != "Rate") {
		return prop.ErrReadOnly
	}
	v, ok := variant.Value().(float64)
	if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
		return prop.ErrInvalidArg
	}
	if key == "Volume" {
		p.server.send(Command{Action: "Volume", Volume: int(math.Round(min(1, max(0, v)) * 100))})
	} else if v == 0 {
		p.server.send(Command{Action: "Pause"})
	} else if v != 1 {
		return prop.ErrInvalidArg
	}
	return nil
}

type rootAPI struct{ send func(Command) }

func (a *rootAPI) Quit() *dbus.Error {
	a.send(Command{Action: "Quit"})
	return nil
}
func (a *rootAPI) Raise() *dbus.Error { return nil }

type playerAPI struct{ send func(Command) }

func (a *playerAPI) command(action string) *dbus.Error {
	a.send(Command{Action: action})
	return nil
}
func (a *playerAPI) Play() *dbus.Error      { return a.command("Play") }
func (a *playerAPI) Pause() *dbus.Error     { return a.command("Pause") }
func (a *playerAPI) PlayPause() *dbus.Error { return a.command("PlayPause") }
func (a *playerAPI) Stop() *dbus.Error      { return a.command("Stop") }
func (a *playerAPI) Next() *dbus.Error      { return a.command("Next") }
func (a *playerAPI) Previous() *dbus.Error  { return a.command("Previous") }

func (a *playerAPI) SeekOffset(int64) *dbus.Error                   { return nil }
func (a *playerAPI) SetPosition(dbus.ObjectPath, int64) *dbus.Error { return nil }
