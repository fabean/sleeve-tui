# <img src="pkgbuild/sleeve-tui.svg" width="44" height="44" alt=""> Sleeve TUI

Sleeve plays albums from your Navidrome library in a Linux terminal. Flip through an artist’s discography in release order, put on a whole record, and open its cover while the music plays. The player draws eight visualizers from the audio, including a wireframe tunnel, a lava lamp, and a scrolling spectrogram.

![Sleeve browsing two records, rendering a cover in color, phosphor dots and ASCII, then playing a track with a live visualizer](docs/album-art-preview.gif)

## Install

You’ll need a Navidrome account and a terminal at least 38 columns wide by 12 rows high. A wider window leaves room for cover art beside the library.

### Install a release

Open the [latest release](https://github.com/fabean/sleeve-tui/releases/latest) and choose a download for your machine. Run `uname -m` to check its architecture.

| System | Download | Install |
| --- | --- | --- |
| Arch Linux or Omarchy on `x86_64` | Package ending in `x86_64.pkg.tar.zst` | Open the package with `sudo pacman -U` followed by its path. It includes the launcher and icon. |
| Linux on `x86_64` | Archive ending in `linux-amd64.tar.gz` | Install mpv 0.41 or newer, extract the archive, and run `./sleeve-tui` inside the extracted folder. |
| Linux on `aarch64` or `arm64` | Archive ending in `linux-arm64.tar.gz` | Follow the same steps as for the AMD64 archive. |

Each release includes SHA-256 checksums and copyable install commands. To put an extracted binary on your path, run `install -Dm755 sleeve-tui "$HOME/.local/bin/sleeve-tui"` inside its folder and make sure `~/.local/bin` is on your `PATH`.

### Build from source on Arch Linux or Omarchy

Run these commands as your regular user. The installer uses `makepkg` to install the Go and mpv dependencies and build a pacman package with the player, launcher entry, and icon.

```sh
sudo pacman -S --needed base-devel git
git clone https://github.com/fabean/sleeve-tui.git
cd sleeve-tui
./bin/install
sleeve-tui
```

You can also open **Sleeve TUI** from the app launcher. To update, run `git pull --ff-only` and `./bin/install` in the same checkout.

### Build from source on other Linux distributions

Install Git, Go 1.27 or newer, and mpv 0.41 or newer. Build and run Sleeve from the checkout.

```sh
git clone https://github.com/fabean/sleeve-tui.git
cd sleeve-tui
./bin/build
./build/sleeve-tui
```

To install the binary for your account, run `install -Dm755 build/sleeve-tui "$HOME/.local/bin/sleeve-tui"`. With `~/.local/bin` on your `PATH`, you can then run `sleeve-tui` from any directory.

## Play your first album

1. On first launch, enter your Navidrome base URL (such as `https://music.example.com`), username, and password. Use **Tab** between fields and **Ctrl+S** to test and save the connection. If desktop Sleeve already has a saved connection, the TUI can use it immediately.
2. Press **2** for Albums, then **/** to search. Type an album title and press **Enter**. Highlight a result and press **p** to play it in disc and track order.
3. Press **4** to watch the player or **z** to open the album cover. **Esc** takes you back. Your desktop’s MPRIS media controls can pause, resume, stop, or skip tracks while another window has focus.

## Covers and visualizers

Sleeve draws the artwork with terminal characters. In the cover viewer, **v** cycles through the original colors, a green phosphor dot print with amber highlights, and plain ASCII. Set `NO_COLOR=1` for monochrome throughout the app.

The default theme uses your terminal palette and picks up Omarchy’s accent and selection colors. To try the **Hacker** theme, press **t**, **2**, then **Enter**. The library opens with a CRT sweep and album titles briefly decode as you browse. Press **a** in the theme picker to toggle those animations.

In the player, press **m** to choose Parallax, Kaleidoscope, Ridgeline, Strange Attractor, Lava Lamp, Spectrum, Spectrogram, or Stereo. Press **f** for a full-screen view. Pause freezes the scene and releases mpv. Resume reopens the stream at the saved position.

## Controls

| Key | Action |
| --- | --- |
| `1` / `2` / `3` / `4` | Open artists, albums, queue, or player |
| `↑` / `↓` or `k` / `j` | Move the selection |
| `Enter` | Open an artist or album, or play from the selected track |
| `/` | Search artists or albums |
| `p` | Play an album or an artist’s discography |
| `a` / `A` | From a track list, queue the selected track or the whole album |
| `Space` / `x` | Pause or resume / stop |
| `n` / `b` | Next / previous track |
| `h` / `l` | Seek back / forward 10 seconds |
| `-` / `+` | Lower / raise volume |
| `v` / `V` | Next / previous visualizer or cover style |
| `Esc` / `?` / `q` | Go back / show help / quit |

You can also double-click a track to play it, click the timeline to seek, or click a cover to enlarge it. The queue lasts for the current session.

## Connection

Press **s** to edit your connection. Sleeve saves your server, username, salt, and Subsonic token in `~/.config/sleeve-tui/connection.json`, or under `$XDG_CONFIG_HOME` if set. Only your account can read the file (mode `0600`). Your password stays out of it.

```sh
sleeve-tui --check                              # Test the saved connection
sleeve-tui --config ~/.config/sleeve-work.json  # Use a separate profile
sleeve-tui --no-import                          # Skip the desktop Sleeve connection
```

## Development

The TUI is written in Go with Bubble Tea. From the checkout, `./bin/test` runs the race-enabled tests, playback integration tests, and `go vet`.

[MIT license](LICENSE)
