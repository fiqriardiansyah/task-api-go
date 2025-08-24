package server

import (
	"github.com/gofiber/fiber/v2"
	"task-api-golang/internal/middleware"
)

func (s *FiberApp) RegisterFiberRoutes() {
	api := s.App.Group("/api")
	v1 := api.Group("/v1")

	RegisterTaskGroup(v1)
	RegisterUserGroup(v1)
	RegisterAuthGroup(v1)

	api.Use(middleware.BaseResponseMiddleware)
}

func RegisterTaskGroup(router fiber.Router) {
	h := InitializeTaskHandler()

	//admin
	admin := router.Group("/admin", middleware.AuthenticationMiddleware)
	admin.Get("/task", h.AdminGetAll)

	//regular
	r := router.Group("/task", middleware.AuthenticationMiddleware)
	r.Post("/", h.Create)
	r.Get("/:id", h.GetById)
	r.Put("/:id", h.Update)
	r.Delete("/:id", h.Delete)
	r.Get("/", h.GetAll)
}

func RegisterUserGroup(router fiber.Router) {
	h := InitializeUserHandler()
	r := router.Group("/user", middleware.AuthenticationMiddleware)
	r.Post("/", h.Create)
	r.Get("/:id", h.GetById)
}

func RegisterAuthGroup(router fiber.Router) {
	h := InitializeAuthHandler()
	r := router.Group("/auth")
	r.Post("/login", h.Login)
	r.Post("/register", h.Register)
	r.Post("/refresh-token", h.RefreshToken)
}
