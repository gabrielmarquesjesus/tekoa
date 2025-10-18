package post

import (
	"database/sql"
	"fmt"
	"tekoa/internal/shared"
)

const id = "id"

const (
	TABLE       = "post"
	CONTENT     = "content"
	CATEGORY    = "category"
	CREATE_TIME = "create_time"
	CREATOR_ID  = "creator_id"
	GROUP_ID    = "group_id"
)

const (
	IMAGE_TABLE      = "image_post"
	Post_ID          = "post_id"
	Path             = "path"
	BlindDescription = "blind_description"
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
	sql := fmt.Sprintf("INSERT INTO %s (%s, %s, %s, %s)",
		TABLE, CONTENT, CATEGORY, CREATE_TIME, CREATOR_ID)
	sql += " VALUES ($1, $2, $3, $4) RETURNING ID"

	row := r.db.QueryRow(sql, post.Content, post.Category, post.CreateTime, post.CreatorID)
	if err := row.Err(); err != nil {
		return err
	}
	err := row.Scan(&post.ID)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) CreateImagePost(imagePost *ImagePost) error {
	sql := fmt.Sprintf("INSERT INTO %s (%s, %s, %s)",
		IMAGE_TABLE, Post_ID, Path, BlindDescription)
	sql += " VALUES ($1, $2, $3) "

	_, err := r.db.Exec(sql, imagePost.PostID, imagePost.Path, imagePost.BlindDescription)
	if err != nil {
		return err
	}
	return nil
}

func (r *Repository) GetAllSimplePost() ([]SimplePost, error) {
	sql := `SELECT post.id, content, category, create_time, person.name, ip.path
			FROM post
			INNER JOIN person ON person.id = post.creator_id
			LEFT JOIN image_post ip ON ip.post_id = post.id`

	var simplePosts []SimplePost
	rows, err := r.db.Query(sql)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sp SimplePost
		var imagePath *string
		if err := rows.Scan(&sp.ID, &sp.Content, &sp.Category, &sp.CreateTime, &sp.CreatorName, &imagePath); err != nil {
			return nil, err
		}
		if imagePath != nil {
			sp.ImagePath = *imagePath
		}
		simplePosts = append(simplePosts, sp)
	}
	if rows.Err() != nil {
		return nil, err
	}
	return simplePosts, nil
}
