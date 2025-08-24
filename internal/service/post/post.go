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

func New(r repo.Post) *Service {
	return &Service{repo: r}
}

func (s *Service) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	// s.repo.Create()
	return &pb.CreateResponse{}, nil
}

func (s *Service) FindByID(ctx context.Context, req *pb.FindByIDRequest) (*pb.FindByIDResponse, error) {
	p, err := s.repo.FindByID(int(req.Id))
	if err != nil {
		return nil, err
	}
	return &pb.FindByIDResponse{Post: &entity.Post{
		Id:       int64(p.Id),
		Title:    p.Title,
		Content:  p.Content,
		Name:     p.Name,
		Hitcount: int64(p.Hitcount),
	}}, nil
}

func (s *Service) Update(ctx context.Context, req *pb.UpdateRequest) (*pb.UpdateResponse, error) {
	return &pb.UpdateResponse{}, nil
}

func (s *Service) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	return &pb.DeleteResponse{}, nil
}
