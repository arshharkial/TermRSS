package feed

import (
	"errors"
	"time"

	"github.com/arshharkial/termrss/internal/db"
	"github.com/mmcdole/gofeed"
	"gorm.io/gorm"
)

type Manager struct {
	DB *gorm.DB
}

func NewManager(database *gorm.DB) *Manager {
	return &Manager{DB: database}
}

func (m *Manager) AddFeed(url string) (*db.Feed, error) {
	// check if already exists
	var existing db.Feed
	if err := m.DB.Where("url = ?", url).First(&existing).Error; err == nil {
		return &existing, errors.New("feed already exists")
	}

	// Validate URL by parsing
	fp := gofeed.NewParser()
	parsed, err := fp.ParseURL(url)
	if err != nil {
		return nil, err
	}

	feed := db.Feed{
		URL:         url,
		Title:       parsed.Title,
		Description: parsed.Description,
		SiteURL:     parsed.Link,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := m.DB.Create(&feed).Error; err != nil {
		return nil, err
	}

	return &feed, nil
}

func (m *Manager) ListFeeds() ([]db.Feed, error) {
	var feeds []db.Feed
	// Preload the specific Article, but just the ID or Count would be better for performance if we had a dedicated struct.
	// For now getting all feeds is fine.
	if err := m.DB.Find(&feeds).Error; err != nil {
		return nil, err
	}
	return feeds, nil
}

func (m *Manager) DeleteFeed(id uint) error {
	return m.DB.Delete(&db.Feed{}, id).Error
}
