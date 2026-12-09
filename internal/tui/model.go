package tui

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"sleeve-tui/internal/config"
	"sleeve-tui/internal/navidrome"
	"sleeve-tui/internal/player"
)

type Model struct {
	covers                                   coverStore
	coverOpen                                bool
	coverViewMode                            coverMode
	appearance, previousAppearance           config.Appearance
	appearanceOpen                           bool
	appearanceError                          error
	motion                                   navMotion
	indexCounts                              [27]int
	albumSeconds, longestTrack               int
	lastClick                                rowClick
	editCursor                               lineCursor
	visual                                   visualizer
	focus, sceneMenu                         bool
	libraryView                              string
	librarySelection, libraryTop             int
	helpOffset                               int
	loading                                  bool
	pendingSongs                             *songsMsg
	ctx                                      context.Context
	path                                     string
	connection                               config.Connection
	client                                   *navidrome.Client
	player                                   *player.Player
	width, height                            int
	view, mode, parent, query                string
	searchInput                              string
	searching, help, busy, playing, paused   bool
	selected, top, offset                    int
	more                                     bool
	artists                                  []navidrome.Artist
	albums                                   []navidrome.Album
	artist                                   navidrome.Artist
	album                                    navidrome.Album
	queue                                    []navidrome.Song
	queueIndex, generation, navID, operation int
	position                                 float64
	volume                                   int
	status                                   string
	form                                     [3]string
	field                                    int
	cancelNav                                context.CancelFunc
}
type resultMsg struct {
	id      int
	view    string
	artists []navidrome.Artist
	albums  []navidrome.Album
	artist  navidrome.Artist
	album   navidrome.Album
	more    bool
	err     error
}
type authMsg struct {
	connection config.Connection
	client     *navidrome.Client
	err        error
}
type songsMsg struct {
	songs      []navidrome.Song
	append     bool
	generation int
	err        error
}
type playbackMsg struct {
	generation int
	err        error
}
type pauseMsg struct {
	generation int
	position   float64
	err        error
}
type positionMsg struct {
	generation int
	position   float64
}
type tickMsg struct{}
type controlMsg struct{ err error }

func New(ctx context.Context, path string, c config.Connection) *Model {
	mode := c.Mode
	if mode != "albums" {
		mode = "artists"
	}
	appearance, appearanceErr := config.LoadAppearance(path)
	return &Model{
		appearance: appearance, appearanceError: appearanceErr,
		motion: navMotion{powerPending: appearance.Theme == config.HackerTheme && !appearance.ReducedMotion},
		ctx:    ctx, path: path, connection: c, client: navidrome.New(c), player: player.New(ctx),
		width: 100, height: 30, mode: mode, view: mode,
		artists: []navidrome.Artist{}, albums: []navidrome.Album{}, queue: []navidrome.Song{},
		queueIndex: -1, volume: 70, busy: c.Token != "", form: [3]string{c.Server, c.User, ""}, status: "Connecting…",
	}
}
func (m *Model) Init() tea.Cmd {
	if m.connection.Token == "" {
		m.view = "settings"
		m.status = ""
		return m.waitPlayer()
	}
	client, c := m.client, m.connection
	return tea.Batch(m.waitPlayer(), func() tea.Msg { return authMsg{connection: c, client: client, err: client.Ping(m.ctx)} })
}
func (m *Model) Close() error {
	m.covers.stop()
	if m.cancelNav != nil {
		m.cancelNav()
	}
	m.client.Close()
	return m.player.Stop()
}
func (m *Model) waitPlayer() tea.Cmd {
	return func() tea.Msg {
		select {
		case event := <-m.player.Events():
			return event
		case <-m.ctx.Done():
			return nil
		}
	}
}
func (m *Model) request(view string, fetch func(context.Context, int) resultMsg) tea.Cmd {
	if m.cancelNav != nil {
		m.cancelNav()
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelNav = cancel
	m.navID++
	id := m.navID
	m.busy = true
	m.status = "Loading…"
	return func() tea.Msg { r := fetch(ctx, id); r.id = id; r.view = view; return r }
}
func (m *Model) root() tea.Cmd {
	m.selected, m.top = 0, 0
	client, mode, query, offset := m.client, m.mode, m.query, m.offset
	return m.request(mode, func(ctx context.Context, id int) resultMsg {
		if query != "" {
			artists, albums, err := client.Search(ctx, query, mode, offset)
			count := len(albums)
			if mode == "artists" {
				count = len(artists)
			}
			return resultMsg{artists: artists, albums: albums, more: count == 100, err: err}
		}
		if mode == "artists" {
			artists, err := client.Artists(ctx)
			return resultMsg{artists: artists, err: err}
		}
		albums, err := client.Albums(ctx, offset)
		return resultMsg{albums: albums, more: len(albums) == 100, err: err}
	})
}
func (m *Model) openArtist(id string) tea.Cmd {
	client, newest := m.client, m.connection.Newest
	return m.request("artist", func(ctx context.Context, requestID int) resultMsg {
		artist, err := client.Artist(ctx, id, newest)
		return resultMsg{artist: artist, albums: artist.Albums, err: err}
	})
}
func (m *Model) openAlbum(id string) tea.Cmd {
	client := m.client
	return m.request("album", func(ctx context.Context, requestID int) resultMsg {
		album, err := client.Album(ctx, id)
		return resultMsg{album: album, err: err}
	})
}
func (m *Model) connect() tea.Cmd {
	c, err := config.Authenticate(strings.TrimSpace(m.form[0]), strings.TrimSpace(m.form[1]), m.form[2])
	if err != nil {
		m.status = err.Error()
		return nil
	}
	c.Mode = m.mode
	c.Newest = m.connection.Newest
	m.form[2] = ""
	m.busy = true
	m.status = "Connecting…"
	client := navidrome.New(c)
	return func() tea.Msg {
		err := client.Ping(m.ctx)
		if err == nil {
			err = config.Save(m.path, c)
		}
		return authMsg{connection: c, client: client, err: err}
	}
}
func (m *Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	before := motionOrigin{view: m.view, picker: m.appearanceOpen, enabled: m.motionEnabled()}
	rows := m.rows()
	_, cmd := m.update(message)
	if m.view != "details" || m.help || m.searching {
		m.focus, m.sceneMenu = false, false
	}
	if m.rows() != rows {
		m.keepVisible()
	}
	return m, m.syncCover(m.animate(m.updateMotion(before, message, cmd)))
}

func (m *Model) update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case coverResult:
		m.receiveCover(msg)
	case visualTick:
		m.visual.scheduled = false
		if m.playing && !m.paused && !m.loading {
			m.visual.sample(m.player.VisualFrame())
		}
	case tea.WindowSizeMsg:
		m.lastClick = rowClick{}
		m.width, m.height = msg.Width, msg.Height
		m.keepVisible()
	case authMsg:
		m.busy = false
		if msg.err != nil {
			msg.client.Close()
			m.searching = false
			m.editCursor = lineCursor{}
			m.view = "settings"
			m.status = msg.err.Error()
			return m, nil
		}
		if m.client != msg.client {
			m.client.Close()
		}
		m.operation++
		m.connection, m.client = msg.connection, msg.client
		m.status = "Connected"
		return m, m.root()
	case resultMsg:
		if msg.id != m.navID {
			return m, nil
		}
		m.busy = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		m.view = msg.view
		m.libraryView = ""
		m.artists = msg.artists
		m.indexCounts = countArtistInitials(msg.artists)
		m.albums = msg.albums
		m.more = msg.more
		m.selected, m.top = 0, 0
		switch msg.view {
		case "artist":
			m.artist = msg.artist
			m.parent = "artist"
		case "album":
			m.album = msg.album
			m.albumSeconds, m.longestTrack = 0, 0
			for _, song := range m.album.Songs {
				m.albumSeconds += max(0, song.Duration)
				m.longestTrack = max(m.longestTrack, song.Duration)
			}
		case "artists", "albums":
			m.album = navidrome.Album{}
			m.artist = navidrome.Artist{}
			m.parent = m.mode
		}
		m.status = ""
		m.keepVisible()
	case songsMsg:
		if msg.generation != m.operation {
			return m, nil
		}
		if m.loading {
			m.pendingSongs = &msg
			return m, nil
		}
		m.busy = false
		if msg.err != nil {
			m.status = msg.err.Error()
			return m, nil
		}
		return m, m.acceptSongs(msg.songs, msg.append)
	case playbackMsg:
		if msg.generation != m.generation {
			return m, nil
		}
		m.loading = false
		if m.pendingSongs != nil {
			r := *m.pendingSongs
			m.pendingSongs = nil
			_, cmd := m.Update(r)
			if cmd == nil && m.playing && !m.paused {
				cmd = tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
			}
			return m, cmd
		}
		if msg.err != nil {
			m.playing = false
			m.status = msg.err.Error()
			return m, nil
		}
		m.status = ""
		return m, tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
	case pauseMsg:
		if msg.generation == m.generation {
			m.loading = false
			if msg.err != nil {
				m.status = msg.err.Error()
			}
			m.position = msg.position
			if m.pendingSongs != nil {
				r := *m.pendingSongs
				m.pendingSongs = nil
				return m.Update(r)
			}
		}
		return m, nil
	case tickMsg:
		if m.playing && !m.paused {
			engine, generation := m.player, m.generation
			return m, func() tea.Msg {
				pos, err := engine.Position()
				if err != nil {
					pos = 0
				}
				return positionMsg{generation: generation, position: pos}
			}
		}
	case positionMsg:
		if msg.generation == m.generation && m.playing && !m.paused {
			m.position = msg.position
			return m, tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
		}
	case player.Event:
		wait := m.waitPlayer()
		if msg.Generation != m.generation {
			return m, wait
		}
		switch msg.Reason {
		case "eof":
			if m.queueIndex+1 < len(m.queue) {
				return m, tea.Batch(wait, m.playIndex(m.queueIndex+1))
			}
			m.playing = false
			m.paused = false
			m.visual.reset()
			m.status = "End of queue"
			return m, tea.Batch(wait, m.stopPlayer())
		case "error":
			m.visual.reset()
			m.playing = false
			m.status = "Cannot play this track; check Navidrome and its audio format."
			return m, tea.Batch(wait, m.stopPlayer())
		}
		return m, wait
	case controlMsg:
		if msg.err != nil {
			m.status = msg.err.Error()
		}
	case tea.PasteMsg:
		if m.appearanceOpen || m.coverOpen {
			return m, nil
		}
		if m.view == "settings" {
			m.editCursor.edit(&m.form[m.field], "", msg.Content)
		} else if m.searching {
			m.editCursor.edit(&m.searchInput, "", msg.Content)
		}
	case tea.MouseClickMsg:
		return m, m.click(msg, time.Now())
	case tea.MouseWheelMsg:
		if m.coverOpen {
			return m, nil
		}
		m.lastClick = rowClick{}
		delta := 0
		switch msg.Button {
		case tea.MouseWheelDown:
			delta = 3
		case tea.MouseWheelUp:
			delta = -3
		}
		if m.appearanceOpen {
			if delta > 0 {
				m.appearanceKey("down")
			}
			if delta < 0 {
				m.appearanceKey("up")
			}
		} else if m.help {
			lastLine := max(0, len(m.helpLines())-m.bodyHeight())
			m.helpOffset = min(lastLine, max(0, m.helpOffset+delta))
		} else if !m.busy && !m.searching && m.count() > 0 {
			m.move(delta)
		}
	case tea.KeyPressMsg:
		m.lastClick = rowClick{}
		return m, m.key(msg)
	}
	return m, nil
}
func (m *Model) key(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		return tea.Quit
	}
	if m.appearanceOpen {
		return m.appearanceKey(key)
	}
	if key == "ctrl+t" || (key == "t" && !m.searching && m.view != "settings") {
		m.previousAppearance = m.appearance
		m.appearanceOpen = true
		return nil
	}
	if m.view == "settings" {
		switch key {
		case "esc":
			if m.connection.Token != "" {
				return m.root()
			}
		case "tab", "down":
			m.field = (m.field + 1) % len(m.form)
			m.editCursor = lineCursor{}
		case "shift+tab", "up":
			m.field = (m.field + len(m.form) - 1) % len(m.form)
			m.editCursor = lineCursor{}
		case "enter":
			if m.field < 2 {
				m.field++
				m.editCursor = lineCursor{}
			} else if !m.busy {
				return m.connect()
			}
		case "ctrl+s":
			if !m.busy {
				return m.connect()
			}
		default:
			m.editCursor.edit(&m.form[m.field], key, msg.Text)
		}
		return nil
	}
	if m.searching {
		switch key {
		case "esc":
			m.searching = false
		case "enter":
			m.query = strings.TrimSpace(m.searchInput)
			m.searching = false
			m.offset = 0
			return m.root()
		default:
			m.editCursor.edit(&m.searchInput, key, msg.Text)
		}
		return nil
	}
	if m.coverOpen {
		switch key {
		case "z", "esc", "backspace":
			m.coverOpen = false
			return nil
		case "v", "V":
			delta := 1
			if key == "V" {
				delta = 2
			}
			m.coverViewMode = coverMode((int(m.coverViewMode) + delta) % 3)
			return nil
		case "r":
			m.retryCover()
			return nil
		case "q":
			return tea.Quit
		case "space", "n", "b", "+", "-", "=":
			// Playback controls continue through the normal handler below.
		default:
			return nil
		}
	}
	if m.sceneMenu {
		if key == "q" {
			return tea.Quit
		}
		if len(key) == 1 && key[0] >= '1' && int(key[0]-'1') < len(visualModes) {
			m.visual.mode = int(key[0] - '1')
			m.sceneMenu = false
			return nil
		}
		switch key {
		case "enter", "m", "esc":
			m.sceneMenu = false
			return nil
		case "up", "k", "V":
			m.visual.cycle(-1)
			return nil
		case "down", "j", "v":
			m.visual.cycle(1)
			return nil
		}
	}
	if m.focus && (key == "esc" || key == "backspace" || key == "left") {
		m.focus = false
		return nil
	}
	if key == "z" && !m.help && !m.sceneMenu && !m.busy {
		m.openCover()
		return nil
	}
	if m.loading {
		switch key {
		case "space", "p", "a", "A", "n", "b", "enter", "right", "x":
			return nil
		}
	}
	if m.help {
		switch key {
		case "j", "down", "pgdown":
			m.helpOffset = min(max(0, len(m.helpLines())-m.bodyHeight()), m.helpOffset+1)
		case "k", "up", "pgup":
			m.helpOffset = max(0, m.helpOffset-1)
		}
		if key == "?" || key == "esc" {
			m.help = false
		}
		if key == "q" {
			return tea.Quit
		}
		return nil
	}
	switch key {
	case "q":
		return tea.Quit
	case "?":
		m.help = true
		m.helpOffset = 0
	case "s":
		m.editCursor = lineCursor{}
		m.view = "settings"
		m.form = [3]string{m.connection.Server, m.connection.User, ""}
	case "/", "ctrl+f":
		m.editCursor = lineCursor{}
		m.searching = true
		m.searchInput = m.query
	case "1", "2":
		if m.busy {
			return nil
		}
		m.mode = "artists"
		if key == "2" {
			m.mode = "albums"
		}
		m.connection.Mode = m.mode
		m.query = ""
		m.offset = 0
		return m.root()
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "pgup", "ctrl+u":
		m.move(-m.rows())
	case "pgdown", "ctrl+d":
		m.move(m.rows())
	case "home", "g":
		m.selected = 0
		m.keepVisible()
	case "end", "G":
		m.selected = max(0, m.count()-1)
		m.keepVisible()
	case "tab":
		if m.view == "queue" || m.view == "details" {
			m.closePanel()
		} else if !m.busy {
			m.openPanel("queue")
		}
	case "3":
		if !m.busy {
			m.openPanel("queue")
		}
	case "4", "i":
		if !m.busy {
			m.openPanel("details")
		}
	case "v", "V":
		direction := 1
		if key == "V" {
			direction = -1
		}
		m.visual.cycle(direction)
	case "m", "f":
		if !m.busy {
			m.openPanel("details")
			if key == "m" {
				m.focus, m.sceneMenu = false, true
			} else {
				m.focus, m.sceneMenu = !m.focus, false
			}
		}
	case "o":
		if m.view == "artist" {
			m.connection.Newest = !m.connection.Newest
			navidrome.SortAlbums(m.albums, m.connection.Newest)
			m.selected, m.top = 0, 0
		}
	case "esc", "backspace", "left":
		if m.view == "queue" || m.view == "details" {
			m.closePanel()
			return nil
		}
		if m.view == "album" && m.parent == "artist" {
			return m.openArtist(m.artist.ID)
		}
		if m.query != "" && (m.view == "artists" || m.view == "albums") {
			m.query = ""
			m.offset = 0
		}
		return m.root()
	case "enter", "right":
		if !m.busy {
			return m.openSelected()
		}
	case "p":
		if !m.busy {
			return m.playSelection(false)
		}
	case "a":
		if !m.busy {
			if m.view == "artist" && m.count() > 0 {
				return m.fetchAlbum(m.albums[m.selected].ID, true)
			}
			return m.playSelection(true)
		}
	case "A":
		if !m.busy {
			if m.view == "album" {
				return m.acceptSongs(slices.Clone(m.album.Songs), true)
			}
			return m.playSelection(true)
		}
	case "space":
		return m.togglePlayback()
	case "n":
		if m.queueIndex+1 < len(m.queue) {
			return m.playIndex(m.queueIndex + 1)
		}
	case "b":
		if m.queueIndex > 0 {
			return m.playIndex(m.queueIndex - 1)
		}
	case "h", "l":
		seconds := 10.0
		if key == "h" {
			seconds = -10
		}
		return m.seekTo(m.position + seconds)
	case "+", "=":
		return m.setVolume(m.volume + 5)
	case "-":
		return m.setVolume(m.volume - 5)
	case "x":
		return m.stopPlayback()
	case "d":
		if m.view == "queue" && m.selected > m.queueIndex && m.selected < len(m.queue) {
			m.queue = slices.Delete(m.queue, m.selected, m.selected+1)
			m.selected = min(m.selected, max(0, len(m.queue)-1))
			m.keepVisible()
		}
	case "c":
		if m.view == "queue" && m.queueIndex >= 0 {
			clear(m.queue[m.queueIndex+1:])
			m.queue = m.queue[:m.queueIndex+1]
			m.keepVisible()
		}
	case "]", "[":
		pageable := m.view == m.mode && (m.mode == "albums" || m.query != "")
		if pageable && !m.busy {
			if key == "]" && m.more {
				m.offset += 100
				return m.root()
			}
			if key == "[" && m.offset > 0 {
				m.offset = max(0, m.offset-100)
				return m.root()
			}
		}
	}
	return nil
}
func (m *Model) openSelected() tea.Cmd {
	if m.selected < 0 || m.selected >= m.count() {
		return nil
	}
	switch m.view {
	case "artists":
		return m.openArtist(m.artists[m.selected].ID)
	case "albums", "artist":
		return m.openAlbum(m.albums[m.selected].ID)
	case "album":
		return m.acceptSongs(slices.Clone(m.album.Songs[m.selected:]), false)
	case "queue":
		return m.playIndex(m.selected)
	}
	return nil
}
func (m *Model) playSelection(appendQueue bool) tea.Cmd {
	if m.count() == 0 {
		return nil
	}
	client := m.client
	switch m.view {
	case "album":
		if appendQueue && m.selected < len(m.album.Songs) {
			return m.acceptSongs([]navidrome.Song{m.album.Songs[m.selected]}, true)
		}
		return m.acceptSongs(slices.Clone(m.album.Songs), false)
	case "artist":
		albums := slices.Clone(m.albums)
		generation := m.beginQueueFetch("Loading all artist albums…")
		return func() tea.Msg {
			songs, err := client.ArtistSongs(m.ctx, albums)
			return songsMsg{songs: songs, append: appendQueue, generation: generation, err: err}
		}
	case "albums":
		return m.fetchAlbum(m.albums[m.selected].ID, appendQueue)
	case "artists":
		id, newest := m.artists[m.selected].ID, m.connection.Newest
		generation := m.beginQueueFetch("Loading artist albums…")
		return func() tea.Msg {
			artist, err := client.Artist(m.ctx, id, newest)
			songs := []navidrome.Song{}
			if err == nil {
				songs, err = client.ArtistSongs(m.ctx, artist.Albums)
			}
			return songsMsg{songs: songs, append: appendQueue, generation: generation, err: err}
		}
	case "queue":
		if !appendQueue {
			return m.playIndex(m.selected)
		}
	}
	return nil
}
func (m *Model) beginQueueFetch(status string) int {
	m.operation++
	m.busy = true
	m.status = status
	return m.operation
}
func (m *Model) fetchAlbum(id string, appendQueue bool) tea.Cmd {
	client := m.client
	generation := m.beginQueueFetch("Loading album…")
	return func() tea.Msg {
		album, err := client.Album(m.ctx, id)
		return songsMsg{songs: album.Songs, append: appendQueue, generation: generation, err: err}
	}
}
func (m *Model) acceptSongs(songs []navidrome.Song, appendQueue bool) tea.Cmd {
	if len(songs) == 0 {
		m.status = "No playable tracks found"
		return nil
	}
	if appendQueue && len(m.queue) > 0 {
		m.queue = append(m.queue, songs...)
		m.status = fmt.Sprintf("Queued %d tracks", len(songs))
		return nil
	}
	m.queue = songs
	m.status = ""
	return m.playIndex(0)
}
func (m *Model) playIndex(index int) tea.Cmd {
	if index < 0 || index >= len(m.queue) {
		return nil
	}
	m.visual.reset()
	return m.playAt(index, 0)
}
func (m *Model) playAt(index int, seconds float64) tea.Cmd {
	if index < 0 || index >= len(m.queue) {
		return nil
	}
	m.generation++
	generation := m.generation
	m.queueIndex = index
	m.position = seconds
	m.loading = true
	m.playing = true
	m.paused = false
	source, volume, engine := m.client.Stream(m.queue[index].ID), m.volume, m.player
	return func() tea.Msg {
		err := engine.LoadAt(source, generation, seconds)
		if err == nil {
			err = engine.Volume(volume)
		}
		return playbackMsg{generation: generation, err: err}
	}
}
func (m *Model) stopPlayer() tea.Cmd {
	engine := m.player
	return func() tea.Msg { return controlMsg{err: engine.Stop()} }
}
func (m *Model) count() int {
	switch m.view {
	case "artists":
		return len(m.artists)
	case "albums", "artist":
		return len(m.albums)
	case "album":
		return len(m.album.Songs)
	case "queue":
		return len(m.queue)
	}
	return 0
}
func (m *Model) openPanel(view string) {
	if m.view == view {
		return
	}
	if m.view != "queue" && m.view != "details" {
		m.libraryView, m.librarySelection, m.libraryTop = m.view, m.selected, m.top
	}
	m.view = view
	m.selected, m.top = max(0, m.queueIndex), 0
	m.keepVisible()
}

func (m *Model) closePanel() {
	m.view = m.libraryView
	if m.view == "" {
		m.view = m.mode
	}
	m.selected, m.top = m.librarySelection, m.libraryTop
	m.libraryView = ""
	m.keepVisible()
}

func (m *Model) move(delta int) {
	m.selected = min(max(0, m.selected+delta), max(0, m.count()-1))
	m.keepVisible()
}
func (m *Model) keepVisible() {
	if m.selected < m.top {
		m.top = m.selected
	}
	if m.selected >= m.top+m.rows() {
		m.top = m.selected - m.rows() + 1
	}
	m.top = min(max(0, m.top), max(0, m.count()-m.rows()))
	m.selected = min(max(0, m.selected), max(0, m.count()-1))
}
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == 0x7f {
			return -1
		}
		return r
	}, s)
}
func clock(seconds int) string { return fmt.Sprintf("%d:%02d", max(0, seconds)/60, max(0, seconds)%60) }
func safeURL(server string) string {
	u, err := url.Parse(server)
	if err != nil {
		return ""
	}
	return u.Host
}
