package controllers

import (
	"encoding/json"
	"melo-chat-be/internal/apis/services"
	"melo-chat-be/internal/configs"
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/utils"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	Service *services.AuthService
}

func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{Service: service}
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func (ac *AuthController) CheckEmailHandler(c *gin.Context) {
	email := c.Query("email")

	if !emailRe.MatchString(email) {
		c.JSON(http.StatusBadRequest, utils.BuildResponseFailed(
			entities.MESSAGE_FAILED_NOT_FOUND, "invalid email format", "bad_request",
		))
		return
	}

	available, err := ac.Service.CheckEmailAvailable(c.Request.Context(), email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.BuildResponseFailed(
			entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error",
		))
		return
	}

	c.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, gin.H{
		"email":     email,
		"available": available,
	}))
}

func (ac *AuthController) RegisterHandler(ctx *gin.Context) {
	var req services.RegisterRequest
	err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, "", err.Error())
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	user, err := ac.Service.Register(ctx, req)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, "", err.Error())
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	ctx.Header("Content-Type", "application/json")

	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, user)
	ctx.JSON(http.StatusOK, resp)
}

func (ac *AuthController) LoginHandler(ctx *gin.Context) {
	var req entities.LoginRequest
	err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, "", err.Error())
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	token, refresh_token, err := ac.Service.Login(ctx, req)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, "Sai tài khoản hoặc mật khẩu!", err.Error())
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	ctx.SetSameSite(http.SameSiteNoneMode)
	ctx.SetCookie(
		"refresh_token",                    // Tên cookie
		refresh_token,                      // Giá trị
		3600*24*30,                         // Thời gian sống (giây) - ví dụ: 30 ngày
		configs.ENV.CookieSetting.EndPoint, // Chỉ gửi cookie khi gọi endpoint này
		configs.ENV.CookieSetting.Domain,   // Domain (nếu deploy, thay bằng domain của bạn)
		true,                               // Secure: false nếu test HTTP, true nếu HTTPS
		true,                               // HttpOnly: ✅ bảo vệ khỏi XSS
	)

	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, entities.LoginResponse{Token: token})
	ctx.JSON(http.StatusOK, resp)
}

func (ac *AuthController) LogoutHandler(ctx *gin.Context) {
	//
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, gin.H{"status": "success"})
	ctx.JSON(http.StatusOK, resp)
}
func (ac *AuthController) ReFreshTokenHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	var token, err = utils.JWT.GenerateAccessToken(meID)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, "", err.Error())
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, entities.LoginResponse{Token: token})
	ctx.JSON(http.StatusOK, resp)
}

func (ac *AuthController) ListSessionsHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	sessions, err := ac.Service.GetUserSessions(ctx, meID)

	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_INTERNAL, "email trong context không phải kiểu string", err.Error())
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, sessions)
	ctx.JSON(http.StatusOK, resp)
}

func (ac *AuthController) LogoutSessionHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	jti := ctx.Param("jti")

	err := ac.Service.RevokeSession(ctx, meID, jti)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, "Đăng xuất phiên thành công")
	ctx.JSON(http.StatusOK, resp)
}
