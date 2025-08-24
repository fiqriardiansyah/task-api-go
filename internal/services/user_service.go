package services

import (
	"task-api-golang/internal/model/domain/user"
	"task-api-golang/internal/repositories"
)

type UserService interface {
	Create(request user.UserRequest) (string, error)
	GetById(string) (user.UserResponse, error)
}

type UserServiceImpl struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &UserServiceImpl{
		repo,
	}
}

func (service *UserServiceImpl) Create(request user.UserRequest) (string, error) {
	id, err := service.repo.Create(request)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (service *UserServiceImpl) GetById(id string) (user.UserResponse, error) {
	data, err := service.repo.GetById(id)
	if err != nil {
		return data, err
	}
	return data, nil
}
