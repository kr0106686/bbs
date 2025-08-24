package main

import (
	"log"
	"net"

	"github.com/kr0106686/bbs/config"
	"github.com/kr0106686/bbs/internal/repo"
	db "github.com/kr0106686/bbs/pkg"
	"google.golang.org/grpc"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("faild config load: %s", err)
	}

	db, err := db.New(db.Config(cfg.DB))
	if err != nil {
		log.Fatalf("faild connect db: %v", err)
	}

	repo.NewPost(db)

	app := grpc.NewServer()

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %s", err)
	}

	if err := app.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
