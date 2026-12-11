package application

import (
	"context"

	"post-it/internal/application/domain"
)

// UserService handles internal account operations.
type UserService struct {
	userRepo UserRepository
}

func NewUserService(repository UserRepository) *UserService {
	return &UserService{userRepo: repository}
}

func (s *UserService) GetUser(ctx context.Context, email string) (domain.User, error) {
	user, found, err := s.userRepo.FindByEmail(ctx, email)
	if err != nil {
		return domain.User{}, err
	}
	if !found {
		return domain.User{}, domain.ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) Register(ctx context.Context, user domain.User) error {
	created, err := s.userRepo.Create(ctx, user)
	if err != nil {
		return err
	}
	if !created {
		return domain.ErrAlreadyRegistered
	}
	return nil
}
