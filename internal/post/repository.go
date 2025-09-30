package post

import (
	"database/sql"
	"fmt"
	"tekoa/internal/shared"
)

const (
	TABLE       = "post"
	CONTENT     = "content"
	CATEGORY    = "category"
	CREATE_TIME = "create_time"
	CREATOR_ID  = "creator_id"
	GROUP_ID    = "group_id"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() *Repository {
	return &Repository{
		db: shared.GetDB(),
	}
}

func (r *Repository) Create(post *Post) error {
	sql := fmt.Sprintf("INSERT INTO %s (%s, %s, %s, %s, %s)",
		TABLE, CONTENT, CATEGORY, CREATE_TIME, CREATOR_ID, GROUP_ID)
	sql += " VALUES ($1, $2, $3, $4, $5)"

	result, err := r.db.Exec(sql, post.Content, post.Category, post.CreateTime, post.CreatorID, post.GroupID)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	post.ID = int(id)
	return nil
}
