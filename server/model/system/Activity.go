package system

import (
	"log"
	"server/plugin/db"
	"time"
)

// Activity records deliberately use hard deletion so unique keys remain reusable.
type Comment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"userId"`
	Mid       int64     `gorm:"not null;index:idx_comment_film_episode" json:"mid,string"`
	Episode   int       `gorm:"not null;index:idx_comment_film_episode" json:"episode"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Comment) TableName() string { return "comments" }

type Favorite struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_favorite_user_mid" json:"-"`
	Mid       int64     `gorm:"not null;uniqueIndex:idx_favorite_user_mid" json:"mid,string"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Favorite) TableName() string { return "favorites" }

type WatchHistory struct {
	ID           uint      `gorm:"primaryKey" json:"-"`
	UserID       uint      `gorm:"not null;uniqueIndex:idx_history_user_mid" json:"-"`
	Mid          int64     `gorm:"not null;uniqueIndex:idx_history_user_mid" json:"mid,string"`
	SourceID     string    `gorm:"size:191;not null" json:"sourceId"`
	EpisodeIndex int       `gorm:"not null" json:"episodeIndex"`
	Episode      string    `gorm:"type:text" json:"episode"`
	Progress     float64   `json:"progress"`
	Duration     float64   `json:"duration"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func (WatchHistory) TableName() string { return "watch_histories" }

func CreateActivityTables() {
	if err := db.Mdb.AutoMigrate(&Comment{}, &Favorite{}, &WatchHistory{}); err != nil {
		log.Println("Create activity tables failed:", err)
	}
}

type CommentInfo struct {
	ID        uint      `json:"id"`
	UserID    uint      `json:"userId"`
	NickName  string    `json:"nickName"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
}
type FavoriteInfo struct {
	Mid       int64          `json:"mid,string"`
	Movie     MovieBasicInfo `json:"movie"`
	CreatedAt time.Time      `json:"createdAt"`
}
type HistoryInfo struct {
	WatchHistory
	Movie MovieBasicInfo `json:"movie"`
}
