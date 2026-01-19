# Building TermRSS: The Comprehensive Guide

This guide is designed for a developer with basic Go knowledge to build **TermRSS**—a professional-grade Terminal RSS Reader—from scratch. We will build a robust cross-platform application that uses a background daemon for fetching feeds and a modern TUI (Terminal User Interface) for reading.

## 🏗️ Architecture Overview

Before writing code, let's understand what we are building. The application is a single binary that behaves differently based on subcommands:

1.  **The Database (`internal/db`)**: SQLite (via CGO-free `glebarez/sqlite`) to store Feeds and Articles.
2.  **The Daemon (`internal/worker`)**: runs in the background, fetches RSS feeds every 15 minutes, parses them, and saves new articles.
3.  **The TUI (`internal/ui`)**: The user interface built with **Bubble Tea** (The Elm Architecture).
4.  **The CLI (`main.go`)**: The entry point that routes commands (`add`, `list`, `daemon`, or default TUI).

---

## 🚀 Phase 1: Setup & Dependencies

**1. Initialize the Project**
Open your terminal and create the project structure.
```bash
mkdir termrss && cd termrss
go mod init github.com/yourname/termrss
mkdir -p internal/db internal/feed internal/ui internal/worker
```

**2. Install Core Libraries**
We rely on the "Charm" stack for the UI, and powerful libraries for the backend.
```bash
# UI Components
go get github.com/charmbracelet/bubbletea@latest  # The TUI framework
go get github.com/charmbracelet/lipgloss@latest   # Styling (CSS for terminal)
go get github.com/charmbracelet/bubbles@latest    # Pre-made components (lists, viewports)

# Backend logic
go get github.com/glebarez/sqlite                 # Pure Go SQLite driver (no CGO required!)
go get gorm.io/gorm                               # The ORM for easy DB operations
go get github.com/mmcdole/gofeed                  # Robust RSS/Atom parser
go get github.com/gen2brain/beeep                 # Cross-platform desktop notifications
go get github.com/jaytaylor/html2text             # Convert RSS HTML content to plain text
go get github.com/pkg/browser                     # To open links in default browser
```

---

## 💾 Phase 2: The Data Layer

We need a persistent way to store data. We use **GORM** with **SQLite**.

**1. Define Models (`internal/db/models.go`)**
These structs map directly to database tables. We use struct tags to define keys and indexes.
```go
package db

import "time"

type Feed struct {
	ID        uint      `gorm:"primaryKey"`
	URL       string    `gorm:"uniqueIndex"`       // Ensure no duplicate feeds
	Title     string
	CreatedAt time.Time
	Articles  []Article // One-to-Many relationship
}

type Article struct {
	ID          uint   `gorm:"primaryKey"`
	FeedID      uint   // Foreign Key
	Title       string
	Link        string `gorm:"uniqueIndex"`        // Ensure no duplicate articles
	Content     string
	Description string
	PublishedAt time.Time
	IsRead      bool
	IsSaved     bool   // For our "Saved Articles" feature
}
```

**2. Database Initialization (`internal/db/database.go`)**
This function opens the SQLite file and ensures the tables exist (`AutoMigrate`).
```go
package db

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Init(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	// Automatically create tables based on structs
	if err := db.AutoMigrate(&Feed{}, &Article{}); err != nil {
		return nil, err
	}
	return db, nil
}
```

---

## ⚙️ Phase 3: The Background Worker

This is the engine of the app. It runs silently, fetching updates so the user always has fresh content.

**1. The Fetcher Logic (`internal/worker/fetcher.go`)**
This function loops through all feeds and processes them.
```go
package worker

import (
	"log"
	"time"
	"github.com/arshharkial/termrss/internal/db"
	"github.com/gen2brain/beeep"
	"github.com/mmcdole/gofeed"
)

func FetchFeeds(database *db.DB) {
	var feeds []db.Feed
	database.Find(&feeds)

	fp := gofeed.NewParser()
	for _, feed := range feeds {
		parsed, err := fp.ParseURL(feed.URL)
		if err != nil {
			log.Printf("Error parsing %s: %v", feed.URL, err)
			continue
		}

		// Update Feed Title if changed
		if feed.Title != parsed.Title {
			database.Model(&feed).Update("title", parsed.Title)
		}

		// Process Items
		for _, item := range parsed.Items {
			// Check if article exists
			var count int64
			database.Model(&db.Article{}).Where("link = ?", item.Link).Count(&count)
			if count == 0 {
				// New Article!
				article := db.Article{
					FeedID:      feed.ID,
					Title:       item.Title,
					Link:        item.Link,
					Content:     item.Content,
					Description: item.Description,
					PublishedAt: *item.PublishedParsed,
				}
				database.Create(&article)
				
				// Send Desktop Notification
				beeep.Notify("TermRSS: "+feed.Title, article.Title, "")
			}
		}
	}
}
```

---

## 🖥️ Phase 4: The TUI (Bubble Tea)

Bubble Tea uses **The Elm Architecture**:
1.  **Model**: The state of the application.
2.  **View**: A function that returns a string (the UI) based on the model.
3.  **Update**: A function that handles messages (keyframes, window resize) and updates the model.

**1. The Model (`internal/ui/model.go`)**
We need to track which "screen" we are on (Feed List, Article List, or Reader).
```go
package ui

import (
    "github.com/charmbracelet/bubbles/list"
    "github.com/charmbracelet/bubbles/viewport"
    "github.com/charmbracelet/bubbles/help"
    "github.com/arshharkial/termrss/internal/db"
)

type sessionState int

const (
	feedListView sessionState = iota
	articleListView
	articleReadingView
)

type Model struct {
	db      *gorm.DB
	state   sessionState
	
    // Components
	feedList    list.Model     // The list of RSS feeds
	articleList list.Model     // The list of articles in a feed
	viewport    viewport.Model // The scrollable reader view
    help        help.Model     // The helpful footer
    
    // State
	activeFeed    db.Feed
	activeArticle db.Article
	showSaved     bool         // Filter toggle
    showLineNumbers bool
    
    // Layout
    width, height int
}
```

**2. The Update Loop (`internal/ui/update.go`)**
This is where interaction happens. We switch on `msg.String()` or helper key bindings.

*Key Logic Patterns:*
- **Switching Views**:
  - If in `feedListView` and User hits `Enter` -> Set `activeFeed`, Load Articles, Switch `state` to `articleListView`.
  - If in `articleListView` and User hits `Esc` -> Switch `state` back to `feedListView`.
- **Global Toggles**:
  - `S`: Toggle `showSaved` (Global Saved mode). Reload articles with `IsSaved = true`.
  - `#`: Toggle `showLineNumbers`. Update the viewport content string.
- **Actions**:
  - `o`: Open `activeArticle.Link` using `browser.OpenURL`.
  - `s`: Toggle `IsSaved` on the selected article and save to DB.

**3. Rendering The View (`internal/ui/view.go`)**
We simply check `m.state` and call `.View()` on the appropriate sub-component.
```go
func (m Model) View() string {
    var content string
	switch m.state {
	case feedListView:
		content = m.feedList.View()
	case articleListView:
		content = m.articleList.View()
	case articleReadingView:
		content = m.viewport.View()
	}
    return content + "\n" + m.help.View(m.keys)
}
```

---

## 🎨 Phase 5: Styling & Polish

This is what makes the app feel "Pro".

**1. Custom List Delegate (`internal/ui/delegate.go`)**
The default list looks okay, but we want visual cues. We implement a custom `list.ItemDelegate`.
- **Render**: Check `item.IsRead`. If true, use a dimmed color style. If `item.IsSaved`, prepend a Gold "★".

**2. The Article Formatter (`internal/ui/update.go`)**
Raw HTML is hard to read. We create a `fmtArticle` helper:
1.  **Parse HTML**: `html2text.FromString(article.Content)`.
2.  **Wrap Text**: Calculate width = `windowWidth * 0.6`. Wrap text to this width using `lipgloss`.
3.  **Gutter**:
    - Iterate over wrapped lines.
    - If `showLineNumbers` is true, render a 4-char wide gray number column.
    - Use `lipgloss.JoinHorizontal` to stitch the gutter and the text line together without overlap.
4.  **Header**: Render Title (Bold/Pink) and Date (Gray) above the body.

---

## 🏁 Phase 6: The Main Entry Point

Finally, wire it all together in `main.go`.

```go
func main() {
    // 1. Init DB
    database, _ := db.Init("termrss.db")

    // 2. Handle CLI Args
    if len(os.Args) > 1 {
        switch os.Args[1] {
        case "daemon":
            // Run Fetcher Loop
            ticker := time.NewTicker(15 * time.Minute)
            for {
                worker.FetchFeeds(database)
                <-ticker.C
            }
        case "add":
            // Add feed to DB
        }
        return
    }

    // 3. Run TUI
    p := tea.NewProgram(ui.NewModel(database), tea.WithAltScreen())
    if _, err := p.Run(); err != nil {
        log.Fatal(err)
    }
}
```

## Congratulations!
You have built a full TUI application with database persistence, background processing, and a polished UI.
