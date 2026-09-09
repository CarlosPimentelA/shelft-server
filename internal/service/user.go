package service

import (
	"context"
	"pdf-reader/internal/repository"

	"github.com/google/uuid"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) EnsureExists(ctx context.Context, clerkUserID, displayName string) (uuid.UUID, error) {
	return s.repo.GetOrCreate(ctx, clerkUserID, displayName)
}
