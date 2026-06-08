package handler

import (
	"errors"
	"net/http"

	"go-boilerplate/internal/domain/user"
	"go-boilerplate/internal/interfaces/http/response"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	userUsecase  user.Usecase
	oauthService user.OAuthService
}

func NewAuthHandler(userUsecase user.Usecase) *AuthHandler {
	return &AuthHandler{userUsecase: userUsecase}
}

func (h *AuthHandler) SetOAuthService(s user.OAuthService) {
	h.oauthService = s
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req user.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	registeredUser, err := h.userUsecase.Register(c.Request().Context(), req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.Created(c, map[string]any{
		"message": "register success, verification code has been sent to email",
		"user":    registeredUser,
	})
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req user.LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	loginResponse, err := h.userUsecase.Login(c.Request().Context(), req)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}

	return response.OK(c, map[string]any{
		"message": "login success",
		"data":    loginResponse,
	})
}

func (h *AuthHandler) GoogleLogin(c echo.Context) error {
	authURL := h.oauthService.GetAuthURL("state")
	return c.Redirect(http.StatusFound, authURL)
}

func (h *AuthHandler) GoogleCallback(c echo.Context) error {
	code := c.QueryParam("code")
	if code == "" {
		return response.BadRequest(c, "missing code query param")
	}

	token, err := h.oauthService.ExchangeToken(c.Request().Context(), code)
	if err != nil {
		return response.BadRequest(c, "failed to exchange token: "+err.Error())
	}

	userInfo, err := h.oauthService.GetUserInfo(c.Request().Context(), token)
	if err != nil {
		return response.InternalServerError(c, errors.New("failed to get user info: "+err.Error()))
	}

	return response.OK(c, map[string]string{
		"email":   userInfo.Email,
		"name":    userInfo.Name,
		"picture": userInfo.Picture,
	})
}

func (h *AuthHandler) VerifyEmail(c echo.Context) error {
	var req user.VerifyEmailRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}

	loginResponse, err := h.userUsecase.VerifyEmail(c.Request().Context(), req)
	if err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OK(c, map[string]any{
		"message": "email verified successfully",
		"data":    loginResponse,
	})
}

func (h *AuthHandler) Logout(c echo.Context) error {
	userID, err := getUserIDFromContext(c)
	if err != nil {
		return response.Unauthorized(c, err.Error())
	}

	if err := h.userUsecase.Logout(c.Request().Context(), userID); err != nil {
		return response.BadRequest(c, err.Error())
	}

	return response.OKMessage(c, "logout success")
}
