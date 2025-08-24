package repositories

import (
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"os"
	jwt "task-api-golang/internal/auth"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/auth"
	"task-api-golang/internal/model/domain/user"
	"time"
)

type AuthRepository interface {
	Login(request auth.LoginRequest) (auth.Token, error)
	Register(request auth.RegisterRequest) (auth.Token, error)
	RefreshToken(refreshToken string) (auth.Token, error)
}

type AuthRepositoryImpl struct {
	db *gorm.DB
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &AuthRepositoryImpl{
		db,
	}
}

func (repo *AuthRepositoryImpl) Login(request auth.LoginRequest) (auth.Token, error) {
	usr := user.User{}
	result := repo.db.First(&usr, "email=?", request.Email)
	tokens := auth.Token{}

	if result.RowsAffected == 0 || result.Error != nil {
		return tokens, exception.BadRequest("Email or password wrong!")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(usr.Password), []byte(request.Password)); err != nil {
		return tokens, exception.BadRequest("Email or password wrong!")
	}

	accessTokenParam := jwt.GenerateTokenParam{
		UserId:   usr.Id,
		Email:    usr.Email,
		Duration: time.Now().Add(30 * time.Minute),
		Secret:   os.Getenv("JWT_SECRET"),
	}

	refreshTokenParam := jwt.GenerateTokenParam{
		UserId:   usr.Id,
		Email:    usr.Email,
		Duration: time.Now().Add((24 * time.Hour) * 30),
		Secret:   os.Getenv("JWT_REFRESH_TOKEN_SECRET"),
	}

	accessToken, err := jwt.GenerateToken(accessTokenParam)
	refreshToken, err := jwt.GenerateToken(refreshTokenParam) // 1 month

	if err != nil {
		return tokens, exception.Internal("Could not generate token")
	}

	tokens.AccessToken = accessToken
	tokens.RefreshToken = refreshToken

	return tokens, nil
}

func (repo *AuthRepositoryImpl) Register(request auth.RegisterRequest) (auth.Token, error) {
	usr := user.User{}
	tokens := auth.Token{}

	result := repo.db.First(&usr, "email=?", request.Email)
	if result.Error == nil {
		return tokens, exception.BadRequest("Email already exist")
	}

	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return tokens, exception.Internal(result.Error.Error())
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return tokens, exception.Internal("Could not generate password")
	}

	usr = user.User{
		Email:     request.Email,
		Password:  string(passwordHash),
		FirstName: request.FirstName,
		LastName:  request.LastName,
	}

	if err := repo.db.Create(&usr).Error; err != nil {
		return tokens, exception.Internal(err.Error())
	}

	accessTokenParam := jwt.GenerateTokenParam{
		UserId:   usr.Id,
		Email:    usr.Email,
		Duration: time.Now().Add(30 * time.Minute),
		Secret:   os.Getenv("JWT_SECRET"),
	}

	refreshTokenParam := jwt.GenerateTokenParam{
		UserId:   usr.Id,
		Email:    usr.Email,
		Duration: time.Now().Add((24 * time.Hour) * 30),
		Secret:   os.Getenv("JWT_REFRESH_TOKEN_SECRET"),
	}

	accessToken, err := jwt.GenerateToken(accessTokenParam)
	refreshToken, err := jwt.GenerateToken(refreshTokenParam) // 1 month

	if err != nil {
		return tokens, exception.Internal("Could not generate token")
	}

	tokens.AccessToken = accessToken
	tokens.RefreshToken = refreshToken

	return tokens, nil
}

func (repo *AuthRepositoryImpl) RefreshToken(refreshToken string) (auth.Token, error) {
	tokens := auth.Token{}
	claims, err := jwt.ValidateToken(refreshToken, os.Getenv("JWT_REFRESH_TOKEN_SECRET"))
	if err != nil {
		return tokens, err
	}

	accessTokenParam := jwt.GenerateTokenParam{
		UserId:   claims.UserId,
		Email:    claims.Email,
		Duration: time.Now().Add(30 * time.Minute),
		Secret:   os.Getenv("JWT_SECRET"),
	}

	fmt.Println(accessTokenParam)

	accessToken, err := jwt.GenerateToken(accessTokenParam)
	if err != nil {
		return tokens, err
	}

	tokens.RefreshToken = refreshToken
	tokens.AccessToken = accessToken

	return tokens, nil
}
