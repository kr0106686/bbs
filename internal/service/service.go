package service

import (
	"github.com/kr0106686/bbs/internal/repo"
	"github.com/kr0106686/bbs/internal/service/post"
)

func NewPost(r repo.Post) *post.Service {
	return post.New(r)
}
