package controller

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/domain/task"
	"task-api-golang/internal/model/domain/user"
	"task-api-golang/internal/services"
)

type TaskController interface {
	Create(ctx *fiber.Ctx) error
	GetById(ctx *fiber.Ctx) error
	Update(ctx *fiber.Ctx) error
	Delete(ctx *fiber.Ctx) error
	GetAll(ctx *fiber.Ctx) error
	AdminGetAll(ctx *fiber.Ctx) error
}

type TaskControllerImpl struct {
	service  services.TaskService
	validate *validator.Validate
}

func NewTaskController(service services.TaskService, validate *validator.Validate) TaskController {
	return &TaskControllerImpl{
		service:  service,
		validate: validate,
	}
}

func (c *TaskControllerImpl) Create(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)

	data := task.TaskRequest{
		UserId: usr.Id,
	}

	if err := ctx.BodyParser(&data); err != nil {
		return err
	}

	if err := c.validate.Struct(data); err != nil {
		return exception.BadRequest(err.Error())
	}

	id, err := c.service.Create(data)
	if err != nil {
		return err
	}

	return ctx.JSON(fiber.Map{
		"id": id,
	})
}

func (c *TaskControllerImpl) GetById(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)
	res, err := c.service.GetById(usr.Id, ctx.Params("id"))
	if err != nil {
		return err
	}
	return ctx.JSON(res)
}

func (c *TaskControllerImpl) Update(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)
	idTask := ctx.Params("id")

	data := task.TaskRequest{
		UserId: usr.Id,
	}

	if err := ctx.BodyParser(&data); err != nil {
		return err
	}

	if err := c.validate.Struct(data); err != nil {
		return exception.BadRequest(err.Error())
	}

	_, err := c.service.Update(idTask, data)
	if err != nil {
		return err
	}

	return ctx.JSON(fiber.Map{
		"id": idTask,
	})
}

func (c *TaskControllerImpl) Delete(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)
	idTask := ctx.Params("id")

	if err := c.service.Delete(usr.Id, idTask); err != nil {
		return err
	}

	return ctx.JSON(fiber.Map{
		"id": idTask,
	})
}

func (c *TaskControllerImpl) GetAll(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)

	query := task.GetAllTaskQuery{
		UserId: usr.Id,
	}
	ctx.QueryParser(&query)

	tasks, err := c.service.GetAll(query)
	if err != nil {
		return err
	}

	return ctx.JSON(tasks)
}

func (c *TaskControllerImpl) AdminGetAll(ctx *fiber.Ctx) error {
	usr := ctx.Locals("user").(*user.User)

	query := task.GetAllTaskQuery{
		UserId: usr.Id,
	}
	ctx.QueryParser(&query)

	tasks, err := c.service.AdminGetAll(query)
	if err != nil {
		return err
	}

	return ctx.JSON(tasks)
}
