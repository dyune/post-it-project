package application

import (
	"context"

	"post-it/internal/application/domain"
)

type PostService struct {
	postRepo PostRepository
}

func NewPostService(postRepo PostRepository) *PostService {
	return &PostService{postRepo: postRepo}
}

func (s *PostService) CreatePost(ctx context.Context, post domain.Post) (domain.Post, error) {
	return s.postRepo.Save(ctx, post)
}

func (s *PostService) DeletePost(ctx context.Context, id string) error {
	deleted, err := s.postRepo.DeleteByID(ctx, id)
	if err != nil {
		return err
	}
	if !deleted {
		return domain.ErrPostNotFound
	}
	return nil
}
