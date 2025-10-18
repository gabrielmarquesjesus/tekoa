package post

import "time"

type Post struct {
	ID         int64
	Content    string
	Category   Category
	CreateTime time.Time
	CreatorID  int64
	GroupID    int64
}

type ImagePost struct {
	ID               int64
	PostID           int64
	Path             string
	BlindDescription string
}

type PostGroup struct {
	ID        int64
	CreatorID int64
	CreatedAt string
	Category  int16
}

type SimplePost struct {
	ID          int64    `json:"id"`
	Content     string   `json:"content"`
	Category    Category `json:"category"`
	CreateTime  string   `json:"create_time"`
	CreatorName string   `json:"creator_name"`
	ImagePath   string   `json:"image_path"`
}
