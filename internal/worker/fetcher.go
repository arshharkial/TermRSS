package worker

import (
	"log"
	"time"

	"github.com/arshharkial/termrss/internal/db"
	"github.com/gen2brain/beeep"
	"github.com/mmcdole/gofeed"
	"gorm.io/gorm"
)

type Worker struct {
	DB     *gorm.DB
	Parser *gofeed.Parser
}

func New(database *gorm.DB) *Worker {
	return &Worker{
		DB:     database,
		Parser: gofeed.NewParser(),
	}
}

func (w *Worker) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run immediately on start
	w.FetchAll()

	for range ticker.C {
		w.FetchAll()
	}
}

func (w *Worker) FetchAll() {
	var feeds []db.Feed
	if err := w.DB.Find(&feeds).Error; err != nil {
		log.Printf("Error fetching feeds from DB: %v", err)
		return
	}

	for _, feed := range feeds {
		w.processFeed(feed)
	}
}

func (w *Worker) processFeed(feed db.Feed) {
	parsedFeed, err := w.Parser.ParseURL(feed.URL)
	if err != nil {
		log.Printf("Error parsing feed %s: %v", feed.URL, err)
		return
	}

	// Update feed metadata
	feed.Title = parsedFeed.Title
	feed.Description = parsedFeed.Description
	feed.SiteURL = parsedFeed.Link
	feed.LastChecked = time.Now()
	w.DB.Save(&feed)

	for _, item := range parsedFeed.Items {
		var existing db.Article
		result := w.DB.Where("link = ?", item.Link).First(&existing)

		if result.Error == gorm.ErrRecordNotFound {
			// New article
			published := time.Now()
			if item.PublishedParsed != nil {
				published = *item.PublishedParsed
			}

			article := db.Article{
				FeedID:      feed.ID,
				Title:       item.Title,
				Link:        item.Link,
				PublishedAt: published,
				Description: item.Description,
				Content:     item.Content,
				IsRead:      false,
			}

			if item.Author != nil {
				article.Author = item.Author.Name
			}

			if err := w.DB.Create(&article).Error; err != nil {
				log.Printf("Error saving article %s: %v", article.Title, err)
			} else {
				// Send notification
				err := beeep.Notify("TermRSS: "+feed.Title, article.Title, "")
				if err != nil {
					log.Printf("Error sending notification: %v", err)
				}
			}
		}
	}
}
