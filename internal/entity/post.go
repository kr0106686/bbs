package entity

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title    string
	Content  string
	Name     string
	Hitcount int
}
