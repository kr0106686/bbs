package repo

import (
	"github.com/kr0106686/bbs/internal/repo/post"
	"gorm.io/gorm"
)

func NewPost(db *gorm.DB) *post.Repo {
	return post.New(db)
}
