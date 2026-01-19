package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/arshharkial/termrss/internal/db"
	"github.com/arshharkial/termrss/internal/feed"
	"github.com/arshharkial/termrss/internal/ui"
	"github.com/arshharkial/termrss/internal/worker"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	dbPath := filepath.Join(home, ".termrss", "termrss.db")

	database, err := db.Init(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Handle CLI commands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "daemon":
			fmt.Println("Starting TermRSS Daemon...")
			w := worker.New(database)
			w.Start(15 * time.Minute)
			return
		case "add":
			if len(os.Args) < 3 {
				log.Fatal("Usage: termrss add <url>")
			}
			url := os.Args[2]
			mgr := feed.NewManager(database)
			f, err := mgr.AddFeed(url)
			if err != nil {
				log.Fatalf("Error adding feed: %v", err)
			}
			fmt.Printf("Added feed: %s\n", f.Title)
			return
		case "list":
			mgr := feed.NewManager(database)
			feeds, err := mgr.ListFeeds()
			if err != nil {
				log.Fatalf("Error listing feeds: %v", err)
			}
			for _, f := range feeds {
				fmt.Printf("%d: %s (%s)\n", f.ID, f.Title, f.URL)
			}
			return
		}
	}

	// Start TUI
	p := tea.NewProgram(ui.NewModel(database), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
