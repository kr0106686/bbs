package app

import (
	"log"

	"github.com/kr0106686/bbs/config"
	"github.com/kr0106686/bbs/internal/repo"
	"github.com/kr0106686/bbs/internal/service"
	db "github.com/kr0106686/bbs/pkg"
)

func Run(cfg config.Config) {
	db, err := db.New(db.Config(cfg.DB))
	if err != nil {
		log.Fatalf("faild connect db: %v", err)
	}

	postRepo := repo.NewPost(db)
	service.NewPost(postRepo)
}
