package middleware

import (
	"github.com/gofiber/fiber/v2"
	"os"
	"strings"
	"task-api-golang/internal/auth"
	"task-api-golang/internal/db"
	"task-api-golang/internal/model/domain/user"
	"task-api-golang/internal/model/web"
)

func unauthorized(ctx *fiber.Ctx, message string) error {
	return ctx.Status(fiber.StatusUnauthorized).JSON(web.ErrorResponse{
		Code:    fiber.StatusUnauthorized,
		Message: message,
		Status:  "UNAUTHORIZED",
	})
}

func AuthenticationMiddleware(ctx *fiber.Ctx) error {
	tokenAuthorization := ctx.Get("Authorization")
	if tokenAuthorization == "" || !strings.HasPrefix(tokenAuthorization, "Bearer ") {
		return unauthorized(ctx, "Missing or invalid Authorization header")
	}

	tokenStr := strings.TrimPrefix(tokenAuthorization, "Bearer ")

	claims, err := auth.ValidateToken(tokenStr, os.Getenv("JWT_SECRET"))
	if err != nil {
		return unauthorized(ctx, "Invalid token")
	}

	dbInstance := db.DBInstance

	var usr user.User
	result := dbInstance.First(&usr, "id = ?", claims.UserId)
	if result.Error != nil || result.RowsAffected == 0 {
		return unauthorized(ctx, "User not found")
	}

	ctx.Locals("user", &usr)

	return ctx.Next()
}
