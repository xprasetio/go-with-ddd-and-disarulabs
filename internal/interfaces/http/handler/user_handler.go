package handler

import (
	"encoding/json"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"go-boilerplate/internal/domain/user"
	"go-boilerplate/internal/interfaces/http/response"
)

type UserHandler struct {
	usecase user.Usecase
}

func NewUserHandler(usecase user.Usecase) *UserHandler {
	return &UserHandler{usecase: usecase}
}

func (h *UserHandler) Profile(c echo.Context) error {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}

	profile, err := h.usecase.GetProfile(c.Request().Context(), userID)
	if err != nil {
		return response.NotFound(c, err.Error())
	}

	return response.OK(c, map[string]any{
		"message": "profile retrieved successfully",
		"data":    profile,
	})
}

func getUserIDFromContext(c echo.Context) (int, error) {
	userID := c.Get("user_id")
	switch value := userID.(type) {
	case int:
		return value, nil
	case int64:
		return int(value), nil
	case float64:
		return int(value), nil
	case json.Number:
		parsed, err := value.Int64()
		if err != nil {
			return 0, err
		}
		return int(parsed), nil
	case string:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return 0, err
		}
		return parsed, nil
	default:
		return 0, jwt.ErrTokenInvalidClaims
	}
}
