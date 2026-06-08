package response

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type ErrorBody struct {
	Error string `json:"error"`
}

type MessageBody struct {
	Message string `json:"message"`
}

func JSON(c echo.Context, statusCode int, data any) error {
	return c.JSON(statusCode, data)
}

func Created(c echo.Context, data any) error {
	return JSON(c, http.StatusCreated, data)
}

func OK(c echo.Context, data any) error {
	return JSON(c, http.StatusOK, data)
}

func Message(c echo.Context, statusCode int, message string) error {
	return JSON(c, statusCode, MessageBody{Message: message})
}

func OKMessage(c echo.Context, message string) error {
	return Message(c, http.StatusOK, message)
}

func Error(c echo.Context, statusCode int, message string) error {
	return JSON(c, statusCode, ErrorBody{Error: message})
}

func BadRequest(c echo.Context, message string) error {
	return Error(c, http.StatusBadRequest, message)
}

func Unauthorized(c echo.Context, message string) error {
	return Error(c, http.StatusUnauthorized, message)
}

func Forbidden(c echo.Context, message string) error {
	return Error(c, http.StatusForbidden, message)
}

func NotFound(c echo.Context, message string) error {
	return Error(c, http.StatusNotFound, message)
}

func InternalServerError(c echo.Context, err error) error {
	return Error(c, http.StatusInternalServerError, err.Error())
}

func NoContent(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
