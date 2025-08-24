package controller

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/user"
	"task-api-golang/internal/services"
)

type UserController interface {
	Create(ctx *fiber.Ctx) error
	GetById(ctx *fiber.Ctx) error
}

type UserControllerImpl struct {
	service  services.UserService
	validate *validator.Validate
}

func NewUserController(service services.UserService, validate *validator.Validate) UserController {
	return &UserControllerImpl{
		service,
		validate,
	}
}

func (controller *UserControllerImpl) Create(ctx *fiber.Ctx) error {
	data := user.UserRequest{}

	if err := ctx.BodyParser(&data); err != nil {
		return err
	}

	if err := controller.validate.Struct(data); err != nil {
		return exception.BadRequest(err.Error())
	}

	id, err := controller.service.Create(data)
	if err != nil {
		return err
	}

	return ctx.JSON(fiber.Map{"id": id})
}

func (controller *UserControllerImpl) GetById(ctx *fiber.Ctx) error {
	id := ctx.Params("id")

	data, err := controller.service.GetById(id)
	if err != nil {
		return err
	}

	return ctx.JSON(data)
}
