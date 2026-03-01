package models

import "time"

type Feed struct {
	ID         int64     `json:"id"`
	URL        string    `json:"url"`
	Title      string    `json:"title"`
	SourceType string    `json:"source_type"`
	FolderID   *int64    `json:"folder_id,omitempty"`
	UserID     int64     `json:"user_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type Folder struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id,omitempty"`
	UserID   int64  `json:"user_id"`
}

type Article struct {
	ID          int64     `json:"id"`
	FeedID      int64     `json:"feed_id"`
	URL         string    `json:"url"`
	Title       string    `json:"title"`
	Content     string    `json:"content,omitempty"`
	PublishedAt time.Time `json:"published_at"`
}

type ReadLaterItem struct {
	UserID    int64     `json:"user_id"`
	ArticleID int64     `json:"article_id"`
	AddedAt   time.Time `json:"added_at"`
}

type RecentlyReadItem struct {
	UserID    int64     `json:"user_id"`
	ArticleID int64     `json:"article_id"`
	ReadAt    time.Time `json:"read_at"`
}

type Favorite struct {
	UserID     int64  `json:"user_id"`
	EntityType string `json:"entity_type"`
	EntityID   int64  `json:"entity_id"`
}

type FeedTreeNode struct {
	ID       int64          `json:"id"`
	Name     string         `json:"name"`
	Kind     string         `json:"kind"`
	Children []FeedTreeNode `json:"children,omitempty"`
}
