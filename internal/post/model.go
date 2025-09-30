package post

type Post struct {
	ID         int
	Content    string
	Category   Category
	CreateTime string
	CreatorID  int64
	GroupID    int64
}

type ImagePost struct {
	ID               int
	PostID           int64
	Path             string
	BlindDescription string
}

type PostGroup struct {
	ID        int
	CreatorID int64
	CreatedAt string
	Category  int16
}

type PostResponse struct {
	ID         int         `json:"id"`
	Content    string      `json:"content"`
	Category   Category    `json:"category"`
	CreateTime string      `json:"create_time"`
	CreatorID  int64       `json:"creator_id"`
	GroupID    int64       `json:"group_id"`
	Images     []ImagePost `json:"images"`
}
