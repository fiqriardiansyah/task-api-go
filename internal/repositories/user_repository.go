package repositories

import (
	"errors"
	"fmt"
	"github.com/jinzhu/copier"
	"gorm.io/gorm"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/user"
)

type UserRepository interface {
	Create(request user.UserRequest) (string, error)
	GetById(string) (user.UserResponse, error)
}

type UserRepositoryImpl struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &UserRepositoryImpl{
		db,
	}
}

func (repo *UserRepositoryImpl) Create(request user.UserRequest) (string, error) {
	data := user.User{}

	if err := copier.Copy(&data, &request); err != nil {
		return "", nil
	}

	result := repo.db.First(&data, "email=?", request.Email)
	if result.RowsAffected != 0 {
		return "", exception.BadRequest(fmt.Sprintf("User with email %s already exist", request.Email))
	}

	if result := repo.db.Create(&data); result.Error != nil {
		return "", result.Error
	}

	return data.Id, nil
}

func (repo *UserRepositoryImpl) GetById(id string) (user.UserResponse, error) {
	data := user.User{}
	userRes := user.UserResponse{}

	result := repo.db.First(&data, "id=?", id)

	if err := copier.Copy(&userRes, &data); err != nil {
		return userRes, err
	}

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return userRes, exception.NotFound("User not found")
		}

		return userRes, result.Error
	}

	return userRes, nil
}
