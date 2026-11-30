package auth

import (
	"context"

	"github.com/wunlight/bifrost/internal/user"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Create(ctx context.Context, name, email, passwordHash string) (*user.User, error)
}

type Service struct {
	userSvc UserService
}

func NewService(userSvc UserService, jwtSecret string) *Service {
	return &Service{userSvc: userSvc}
}

func (s *Service) Register(ctx context.Context, payload RegisterPayload) (*RegisterResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(payload.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u, err := s.userSvc.Create(ctx, payload.Name, payload.Email, string(hash))
	if err != nil {
		return nil, err
	}

	return &RegisterResponse{
		Name:      u.Name,
		CreatedAt: u.CreatedAt,
	}, nil
}
