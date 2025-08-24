package post

import (
	"context"

	"github.com/kr0106686/entity"
	"gorm.io/gorm"
)

type Repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repo {
	return &Repo{db}
}

func (r *Repo) FindByID(id int) (entity.Post, error) {
	ctx := context.Background()
	return gorm.G[entity.Post](r.db).Where("id = ?", id).First(ctx)
}

func (r *Repo) Create(p *entity.Post) error {
	ctx := context.Background()
	return gorm.G[entity.Post](r.db).Create(ctx, p)
}

func (r *Repo) Delete(id int) (int, error) {
	ctx := context.Background()
	return gorm.G[entity.Post](r.db).Where("id = ?", id).Delete(ctx)
}

func (r *Repo) Update(p *entity.Post) (int, error) {
	ctx := context.Background()
	return gorm.G[entity.Post](r.db).Where("id = ?", p.Id).Updates(ctx, entity.Post{Id: p.Id, Title: p.Title, Content: p.Content, Name: p.Name, Hitcount: p.Hitcount, Created: p.Created})
}
