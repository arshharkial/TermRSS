# TermRSS

A simple, resource-efficient RSS reader for the terminal, built with Go.

## Features
- **TUI**: Clean terminal interface with Vim-like navigation.
- **Background Worker**: Fetches feeds in the background and sends desktop notifications.
- **Cross-Platform**: Runs on macOS, Linux, and Windows.
- **Resource Efficient**: Uses SQLite and minimal dependencies.

## Installation

### Prerequisites
- Go 1.21+
- A [Nerd Font](https://www.nerdfonts.com/) installed (recommended for icons, though currently minimal usage).

### Build from Source
```bash
git clone https://github.com/arshharkial/termrss.git
cd termrss
go build -o termrss
```

## Usage

### 1. Add Feeds
Add RSS feeds using the CLI:
```bash
./termrss add https://news.ycombinator.com/rss
./termrss add https://lobste.rs/rss
```

### 2. Start Background Worker (Optional but Recommended)
To enable background fetching and notifications, run the daemon in the background:
```bash
./termrss daemon &
```
*Note: You might want to set this up as a system service or launch agent.*

### 3. Run the TUI
Start the main interface:
```bash
./termrss
```

## Key Bindings

| Key | Action |
| --- | --- |
| `j` / `↓` | Move down |
| `k` / `↑` | Move up |
| `Enter` | Select Feed / Open Article |
| `Esc` | Go Back |
| `s` | Toggle Saved (Article List/View) |
| `u` | Mark Unread (Article List) |
| `S` | Filter Saved Articles (Global) |
| `o` | Open in Browser (Article View) |
| `?` | Toggle Help |
| `#` | Toggle Line Numbers |
| `q` | Quit (from Feed List) |
| `Ctrl+C` | Force Quit |

## Changelog

### v1.0.0 - Initial Release
- **Core**: RSS Parsing, SQLite Storage, Background Worker.
- **UI**: Bubbletea TUI with Feed List and Article Reader.
- **UX**: 
    - Global Saved List (`S`).
    - Visual Indicators for Saved/Read status.
    - Toggleable Line Numbers (`#`).
    - Browser Integration (`o`).
    - Help View (`?`).
    - **Auto-Refresh**: UI updates automatically when new articles arrive.
- **Docs**: Comprehensive [TUTORIAL.md](./TUTORIAL.md).

## Architecture
- **Language**: Go
- **UI**: Bubbletea + Lipgloss
- **DB**: SQLite (glebarez implementation, CGO-free)
- **RSS Parsing**: gofeed
- **Notifications**: beeep

## License
MIT
