package post

import (
	"context"

	"github.com/kr0106686/bbs/internal/repo"
	pb "github.com/kr0106686/bbs/proto/bbspb"
	"github.com/kr0106686/entity"
)

type Service struct {
	pb.BbsServer
	repo repo.Post
}

func (s *Service) FindByID(ctx context.Context, req *pb.FindByIDRequest) (*pb.FindByIDResponse, error) {
	p, err := s.repo.FindByID(int(req.Id))
	if err != nil {
		return nil, err
	}
	return &pb.FindByIDResponse{Post: &entity.Post{
		Id:       int64(p.ID),
		Title:    p.Title,
		Content:  p.Content,
		Name:     p.Name,
		Hitcount: int64(p.Hitcount),
	}}, nil
}

func New(r repo.Post) *Service {
	return &Service{repo: r}
}
