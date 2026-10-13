# Sleeve TUI

An album-first Navidrome player built with Go and Bubble Tea v2. Run `sleeve-tui`, or open **Sleeve TUI** in the Omarchy app launcher.

It starts in Artists or Albums, searches the chosen collection, orders an artist's albums by original release date, release date, or year, and plays albums in disc/track order. Undated releases come last in either direction. There is no playlist-centered home screen.

## Listening

| Key | Action |
| --- | --- |
| `1` / `2` | Artists / Albums |
| arrows or `j` / `k` | Move selection |
| Enter | Open artist or album; start at selected track; jump within queue |
| `p` | Play full album, or full artist in the displayed album order |
| `a` | Queue selected album or track; in artist list, queue the full artist |
| `A` | Queue whole album; on artist page, queue all albums in displayed order |
| `/` or Ctrl+F | Search; Enter submits, Esc cancels |
| `o` | Switch artist albums between oldest and newest first |
| Tab | Queue / return to library |
| `i` | Current track details |
| Space | Pause / resume; start selected collection when nothing is playing |
| `n` / `b` | Next / previous track |
| `h` / `l` | Seek backward / forward 10 seconds |
| `+` / `-` | Volume |
| `d` | Remove selected upcoming queue entry |
| `c` | Clear upcoming queue entries |
| `[` / `]` | Previous / next album or search page |
| PgUp / PgDn, Ctrl+U / Ctrl+D | Move one screen |
| `g` / `G` | First / last entry |
| Esc or Backspace | Back; clear a library search |
| `s` | Connection settings |
| `?` | Help |
| `x` | Stop and release decoder RAM |
| `q` or Ctrl+C | Quit and stop audio |

Mouse wheel moves three rows per event. Only visible rows are rendered, even for a large artist list. Albums and search results are fetched in pages of 100; previous pages are replaced rather than retained. Artist pages use `getArtist`'s full discography. Full-artist playback gathers each album sequentially and replaces the queue only when all requests succeed. Queues last for the session; undo history, artwork, lyrics and a downloaded library cache are intentionally omitted.

Pause saves the exact decoder position and closes the decoder. Resume reopens the stream at that position; it can take a moment, depending on the server. Stopping, finishing the queue, or quitting also closes the decoder. Terminal foreground/background and ANSI accent colors come from the terminal's Omarchy theme; no separate UI theme renderer or filesystem watcher is required.

## Connection

If no TUI connection exists, Sleeve TUI reads desktop Sleeve's saved connection from `$XDG_DATA_HOME/Sleeve/sleeve/connection.json` (normally `~/.local/share/Sleeve/sleeve/connection.json`). It does not modify that file. Use `--no-import` to disable this behavior.

Settings uses Tab to select Server URL, Username or Password. Enter advances through the fields; Ctrl+S tests and saves. Password input is masked. Only a salted Subsonic token is saved, atomically and with mode 0600, in `$XDG_CONFIG_HOME/sleeve-tui/connection.json` (normally `~/.config/sleeve-tui/connection.json`). Use `--config /path/to/connection.json` for a separate connection. Use HTTPS for untrusted networks.

`--check` verifies the saved connection and exits. `--version` and `--help` do not start the TUI or decoder.

## Memory

The Go binary is built without CGO or debug symbols. Its runtime has an 8 MiB soft Go-memory limit; that is not a total RSS cap. The decoder starts lazily and uses a 256 KiB forward packet buffer, zero backward cache, 0.3-second readahead and a 0.15-second audio buffer. Video, cover display, user configuration, Lua UI scripts and built-in overlays are disabled. All authenticated stream URLs go through a private Unix IPC socket rather than command-line arguments; player diagnostics are suppressed to keep those URLs out of logs.

Measured on Josh's Omarchy desktop with its real Navidrome library and an AAC/M4A track:

| State | Resident RAM | Proportional RAM |
| --- | ---: | ---: |
| Browsing or paused, no decoder | about 20 MiB | about 20 MiB |
| Playing, TUI + mpv | about 92 MiB | about 67 MiB |

Measurements exclude the terminal and shared system audio service. Proportional RAM accounts for shared library pages. Usage varies with codec, library size, queue length and system library sharing. The earlier Qt Sleeve measurement was 288 MiB resident / 153 MiB proportional. A minimal FFmpeg/ALSA pipeline was also measured: its total resident footprint was close to mpv's, while losing mpv's reliable IPC, seeking and volume controls, so mpv is retained.

The small audio buffer prioritizes RAM over resilience to slow or jittery network connections. mpv must be available. Decoder errors appear in the TUI. No scrobbling or queue persistence is implemented.

## Build and install

```
./bin/build
./bin/test
./bin/install
```

Go 1.27+, mpv 0.41+, and an audio output are used by this build. Bubble Tea and its dependencies are pinned in `go.mod`/`go.sum`. No Cobra/Viper stack is needed for this single-purpose command with a few flags. `bin/test` runs unit and integration tests with the race detector, plus `go vet`. Integration tests use temporary config files, a mock Navidrome server, and real silent WAV playback. They verify date/track order, URL encoding, private token storage, bounded rendering, wheel navigation, full-album queue actions, decoder lifecycle and saved-position restart.

`bin/install` packages `/usr/bin/sleeve-tui`, its terminal launcher entry and its icon through `makepkg -fsi`. Normal terminal installs use sudo. A graphical agent can use a temporary makepkg configuration with `PACMAN_AUTH=(pkexec)`.

MIT licensed. The Sleeve icon retains its original attribution.

References: [Bubble Tea v2](https://github.com/charmbracelet/bubbletea), [mpv JSON IPC and buffer options](https://mpv.io/manual/stable/).
