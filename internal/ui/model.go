package ui

import (
	"time"

	"github.com/arshharkial/termrss/internal/db"
	"github.com/arshharkial/termrss/internal/feed"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"gorm.io/gorm"
)

type sessionState int

const (
	feedListView sessionState = iota
	articleListView
	articleReadingView
)

type tickMsg time.Time

type Model struct {
	db      *gorm.DB
	feedMgr *feed.Manager
	state   sessionState

	// Feed List
	feedList list.Model

	// Article List
	articleList list.Model
	activeFeed  db.Feed

	// Article Reader
	viewport      viewport.Model
	activeArticle db.Article
	ready         bool

	// Filering
	showSaved bool

	// Preferences
	showLineNumbers bool

	// Help
	keys KeyMap
	help help.Model

	// Window size
	width  int
	height int
	err    error
}

func NewModel(database *gorm.DB) Model {
	mgr := feed.NewManager(database)

	// Feeds list init
	fl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	fl.Title = "Feeds"

	// Articles list init
	delegate := newArticleDelegate()
	al := list.New([]list.Item{}, delegate, 0, 0)
	al.Title = "Articles"

	// Help
	h := help.New()
	h.Styles.ShortKey = lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true) // Orange/Gold
	h.Styles.ShortDesc = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	h.Styles.FullKey = lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Bold(true)
	h.Styles.FullDesc = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))

	return Model{
		db:              database,
		feedMgr:         mgr,
		state:           feedListView,
		feedList:        fl,
		articleList:     al,
		keys:            DefaultKeyMap(),
		help:            h,
		showLineNumbers: true,
	}
}

func (m Model) Init() tea.Cmd {
	// Start ticker and load initial feeds
	return tea.Batch(
		loadFeeds(m.feedMgr),
		tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
			return tickMsg(t)
		}),
	)
}

// Commands
func loadFeeds(mgr *feed.Manager) tea.Cmd {
	return func() tea.Msg {
		feeds, err := mgr.ListFeeds()
		if err != nil {
			return errMsg{err}
		}
		return feedsLoadedMsg{feeds}
	}
}

func loadArticles(database *gorm.DB, feedID uint, showSaved bool) tea.Cmd {
	return func() tea.Msg {
		var articles []db.Article
		var tx *gorm.DB
		if showSaved {
			tx = database.Where("is_saved = ?", true)
		} else {
			tx = database.Where("feed_id = ?", feedID)
		}
		// Find articles for feed, order by date desc
		if err := tx.Order("published_at desc").Find(&articles).Error; err != nil {
			return errMsg{err}
		}
		return articlesLoadedMsg{articles}
	}
}

// Messages
type feedsLoadedMsg struct {
	feeds []db.Feed
}

type articlesLoadedMsg struct {
	articles []db.Article
}

type errMsg struct{ err error }

func (e errMsg) Error() string { return e.err.Error() }

// List Item implementations
type feedItem struct {
	f db.Feed
}

func (i feedItem) Title() string       { return i.f.Title }
func (i feedItem) Description() string { return i.f.URL } // Use URL as description
func (i feedItem) FilterValue() string { return i.f.Title }

type articleItem struct {
	a db.Article
}

func (i articleItem) Title() string {
	if i.a.IsSaved {
		return "★ " + i.a.Title
	}
	return i.a.Title
}
func (i articleItem) Description() string { return i.a.PublishedAt.Format("Jan 02 15:04") }
func (i articleItem) FilterValue() string { return i.a.Title }
