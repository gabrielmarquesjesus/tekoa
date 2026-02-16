package comment

type Comment struct {
	Id        int64  `json:"id"`
	Content   string `json:"content"`
	CreatorId int64  `json:"creator_id"`
	PostId    int64  `json:"post_id"`
	CreatedAt string `json:"created_at"`
	ParentId  *int64 `json:"parent_id,omitempty"`
}
