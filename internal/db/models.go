package db

import (
	"time"

	"gorm.io/gorm"
)

type Feed struct {
	ID          uint `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	URL         string         `gorm:"uniqueIndex;not null"`
	Title       string
	Description string
	SiteURL     string
	LastChecked time.Time
	Articles    []Article `gorm:"foreignKey:FeedID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type Article struct {
	ID          uint `gorm:"primaryKey"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	FeedID      uint           `gorm:"index;not null"`
	Title       string
	Link        string `gorm:"uniqueIndex;not null"`
	PublishedAt time.Time
	Description string
	Content     string
	Author      string
	IsRead      bool `gorm:"default:false;index"`
	IsSaved     bool `gorm:"default:false;index"`
	Feed        Feed
}
