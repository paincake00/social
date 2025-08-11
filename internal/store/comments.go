package store

import "database/sql"

type Comment struct {
	ID        int64  `json:"id"`
	PostID    int64  `json:"post_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
	UserID    int64  `json:"user_id"`
	User      User   `json:"user"`
}

type CommentRepository struct {
	db *sql.DB
}
