package comment

import (
	"database/sql"
	"tekoa/internal/shared"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() *Repository {
	return &Repository{db: shared.GetDB()}
}

const (
	ID         string = "id"
	CONTENT    string = "content"
	CREATOR_ID string = "creator_id"
	POST_ID    string = "post_id"
	CREATED_AT string = "created_at"
	PARENT_ID  string = "parent_id"
)

func (repo *Repository) Create(c *Comment) error {
	sql := `INSERT INTO comment (content, creator_id, post_id, created_at, parent_id) VALUES ($1, $2, $3, $4, $5)`
	_, err := repo.db.Exec(sql, c.Content, c.CreatorId, c.PostId, c.CreatedAt, c.ParentId)
	if err != nil {
		return err
	}
	return err
}

func (repo *Repository) GetCommentsByPostID(postID int64) (comments []Comment, err error) {
	rows, err := repo.db.Query("SELECT id, content, creator_id, post_id, created_at, parent_id FROM comment WHERE post_id = $1", postID)
	if err != nil {
		return nil, err
	}

	if rows.Err() != nil {
		if rows.Err() != sql.ErrNoRows {
			comments := []Comment{}
			return comments, nil
		}
		return nil, rows.Err()
	}

	var comment Comment
	if rows.Next() {
		rows.Scan(
			&comment.Id,
			&comment.Content,
			&comment.CreatorId,
			&comment.PostId,
			&comment.CreatedAt,
			&comment.ParentId,
		)
		comments = append(comments, comment)
	}

	return nil, nil
}
