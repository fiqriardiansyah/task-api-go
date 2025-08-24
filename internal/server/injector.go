//go:build wireinject
// +build wireinject

package server

import (
	"github.com/go-playground/validator/v10"
	"github.com/google/wire"
	"task-api-golang/internal/controller"
	"task-api-golang/internal/db"
	"task-api-golang/internal/repositories"
	"task-api-golang/internal/services"
)

var configset = wire.NewSet(db.New, wire.Value([]validator.Option{}), validator.New)

func InitializeTaskHandler() controller.TaskController {
	wire.Build(configset, repositories.NewTaskRepository, services.NewTaskService, controller.NewTaskController)
	return nil
}

func InitializeUserHandler() controller.UserController {
	wire.Build(configset, repositories.NewUserRepository, services.NewUserService, controller.NewUserController)
	return nil
}

func InitializeAuthHandler() controller.AuthController {
	wire.Build(configset, repositories.NewAuthRepository, services.NewAuthService, controller.NewAuthController)
	return nil
}
