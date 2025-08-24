package post

import "gorm.io/gorm"

type Repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repo {
	return &Repo{db}
}

func (r *Repo) Find() {
}
