package server

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"task-api-golang/internal/exception"
	"task-api-golang/internal/model/web"
	"time"
)

type FiberApp struct {
	*fiber.App
}

func New() *FiberApp {

	app := fiber.New(fiber.Config{
		IdleTimeout: time.Second * 5,
		AppName:     "Task API",
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			if e, ok := err.(*exception.AppError); ok {
				return ctx.Status(e.Code).JSON(web.ErrorResponse{
					Code:    e.Code,
					Message: e.Message,
					Status:  e.Status,
				})
			}

			return ctx.Status(fiber.StatusInternalServerError).JSON(web.ErrorResponse{
				Code:    fiber.StatusInternalServerError,
				Message: err.Error(),
				Status:  "INTERNAL SERVER ERROR",
			})
		},
	})

	app.Use(recover.New(recover.Config{
		EnableStackTrace: true,
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS,PATCH",
		AllowHeaders:     "Accept,Authorization,Content-Type",
		AllowCredentials: false, // credentials require explicit origins
		MaxAge:           300,
	}))

	return &FiberApp{
		App: app,
	}
}
