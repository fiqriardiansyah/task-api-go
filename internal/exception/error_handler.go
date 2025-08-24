package exception

import (
	"net/http"
	"task-api-golang/internal/model/web"
)

type AppError web.ErrorResponse

func (e *AppError) Error() string {
	return e.Message
}

func BadRequest(msg string) *AppError {
	return &AppError{
		Message: msg,
		Code:    http.StatusBadRequest,
		Status:  "BAD REQUEST",
	}
}

func NotFound(msg string) *AppError {
	return &AppError{
		Message: msg,
		Code:    http.StatusNotFound,
		Status:  "NOT FOUND",
	}
}

func Internal(msg string) *AppError {
	return &AppError{
		Message: msg,
		Code:    http.StatusInternalServerError,
		Status:  "INTERNAL SERVER ERROR",
	}
}
