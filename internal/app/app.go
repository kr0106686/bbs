package app

import (
	"log"
	"net"

	"github.com/kr0106686/bbs/config"
	"github.com/kr0106686/bbs/internal/repo"
	"github.com/kr0106686/bbs/internal/service"
	db "github.com/kr0106686/bbs/pkg"
	pb "github.com/kr0106686/bbs/proto/bbspb"
	"google.golang.org/grpc"
)

func Run(cfg *config.Config) {
	db, err := db.New(db.Config(cfg.DB))
	if err != nil {
		log.Fatalf("faild connect db: %v", err)
	}

	postRepo := repo.NewPost(db)
	sv := service.NewPost(postRepo)

	app := grpc.NewServer()
	pb.RegisterBbsServer(app, sv)

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("failed to listen: %s", err)
	}

	log.Printf("🚀 gRPC server listening on :%s", cfg.Port)
	if err := app.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
