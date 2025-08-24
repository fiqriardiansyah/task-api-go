package middleware

import (
	"encoding/json"
	"github.com/gofiber/fiber/v2"
	"task-api-golang/internal/model/web"
)

func BaseResponseMiddleware(ctx *fiber.Ctx) error {
	if err := ctx.Next(); err != nil {
		return err
	}

	var body interface{}
	if err := json.Unmarshal(ctx.Response().Body(), &body); err != nil {
		return err
	}

	baseResponse := web.BaseResponseWeb{
		Code:   ctx.Response().StatusCode(),
		Status: "SUCCESS",
		Data:   body,
	}

	dataJson, err := json.Marshal(baseResponse)
	if err != nil {
		return err
	}

	ctx.Response().Header.SetContentType("application/json")
	ctx.Response().SetBody(dataJson)
	return nil
}
