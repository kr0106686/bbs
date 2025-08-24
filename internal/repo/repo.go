package repo

import (
	"github.com/kr0106686/bbs/internal/entity"
	"github.com/kr0106686/bbs/internal/repo/post"
	"gorm.io/gorm"
)

type Post interface {
	Create(p *entity.Post) error
	Delete(id int) (int, error)
	FindByID(id int) (entity.Post, error)
	Update(p *entity.Post) (int, error)
}

func NewPost(db *gorm.DB) *post.Repo {
	return post.New(db)
}
