package services

import (
	"task-api-golang/internal/model/domain/auth"
	"task-api-golang/internal/repositories"
)

type AuthService interface {
	Login(request auth.LoginRequest) (auth.Token, error)
	Register(request auth.RegisterRequest) (auth.Token, error)
	RefreshToken(refreshToken string) (auth.Token, error)
}

type AuthServiceImpl struct {
	repo repositories.AuthRepository
}

func NewAuthService(repo repositories.AuthRepository) AuthService {
	return &AuthServiceImpl{
		repo,
	}
}

func (service *AuthServiceImpl) Login(request auth.LoginRequest) (auth.Token, error) {
	return service.repo.Login(request)
}

func (service *AuthServiceImpl) Register(request auth.RegisterRequest) (auth.Token, error) {
	return service.repo.Register(request)
}

func (service *AuthServiceImpl) RefreshToken(refreshToken string) (auth.Token, error) {
	return service.repo.RefreshToken(refreshToken)
}
