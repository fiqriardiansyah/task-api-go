package controller

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"strings"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/auth"
	"task-api-golang/internal/services"
)

type AuthController interface {
	Login(ctx *fiber.Ctx) error
	Register(ctx *fiber.Ctx) error
	RefreshToken(ctx *fiber.Ctx) error
}

type AuthControllerImpl struct {
	service  services.AuthService
	validate *validator.Validate
}

func NewAuthController(service services.AuthService, validate *validator.Validate) AuthController {
	return &AuthControllerImpl{
		service,
		validate,
	}
}

func (controller *AuthControllerImpl) Login(ctx *fiber.Ctx) error {
	loginRequest := auth.LoginRequest{}

	if err := ctx.BodyParser(&loginRequest); err != nil {
		return exception.BadRequest(err.Error())
	}

	if err := controller.validate.Struct(loginRequest); err != nil {
		return exception.BadRequest(err.Error())
	}

	token, err := controller.service.Login(loginRequest)
	if err != nil {
		return err
	}
	return ctx.Status(fiber.StatusOK).JSON(token)
}

func (controller *AuthControllerImpl) Register(ctx *fiber.Ctx) error {
	registerRequest := auth.RegisterRequest{}
	if err := ctx.BodyParser(&registerRequest); err != nil {
		return exception.BadRequest(err.Error())
	}

	if err := controller.validate.Struct(registerRequest); err != nil {
		return exception.BadRequest(err.Error())
	}

	token, err := controller.service.Register(registerRequest)
	if err != nil {
		return err
	}
	return ctx.Status(fiber.StatusCreated).JSON(token)
}

func (controller *AuthControllerImpl) RefreshToken(ctx *fiber.Ctx) error {
	authorizationStr := ctx.Get("Authorization")
	if authorizationStr == "" || !strings.HasPrefix(authorizationStr, "Bearer ") {
		return exception.BadRequest("Missing or invalid Authorization header")
	}

	refreshToken := strings.TrimPrefix(authorizationStr, "Bearer ")
	tokens, err := controller.service.RefreshToken(refreshToken)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusOK).JSON(tokens)
}
