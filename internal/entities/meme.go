package entities

import "time"

type Meme struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	OwnerID   int64     `gorm:"not null;index"`
	FileID    string    `gorm:"not null"`
	MediaType string    `gorm:"not null"`
	Keywords  string    `gorm:"not null"`
	CreatedAt time.Time
}
