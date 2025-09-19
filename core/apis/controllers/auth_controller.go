package controllers

import (
	"encoding/json"
	"melo-chat-be/config"
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	Service *services.AuthService
}

func NewAuthController(service *services.AuthService) *AuthController {
	return &AuthController{Service: service}
}

func (ac *AuthController) RegisterHandler(ctx *gin.Context) {
	var req services.RegisterRequest
	err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := ac.Service.Register(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ctx.Header("Content-Type", "application/json")

	ctx.JSON(http.StatusOK, user)
}

func (ac *AuthController) LoginHandler(ctx *gin.Context) {
	var req services.LoginRequest
	err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, refresh_token, err := ac.Service.Login(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Sai tài khoản hoặc mật khẩu!"})
		return
	}

	ctx.SetCookie(
		"refresh_token",                   // Tên cookie
		*refresh_token,                    // Giá trị
		3600*24*30,                        // Thời gian sống (giây) - ví dụ: 30 ngày
		config.ENV.CookieSetting.EndPoint, // Chỉ gửi cookie khi gọi endpoint này
		config.ENV.CookieSetting.Domain,   // Domain (nếu deploy, thay bằng domain của bạn)
		true,                              // Secure: false nếu test HTTP, true nếu HTTPS
		true,                              // HttpOnly: ✅ bảo vệ khỏi XSS
	)

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func (ac *AuthController) LogoutHandler(ctx *gin.Context) {
	// var req services.LoginRequest
	// err := json.NewDecoder(ctx.Request.Body).Decode(&req)
	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }

	// token, refresh_token, err := ac.Service.Logout(ctx, req)
	// if err != nil {
	// 	ctx.JSON(http.StatusBadRequest, gin.H{"error": "Sai tài khoản hoặc mật khẩu!"})
	// 	return
	// }

	// ctx.SetCookie(
	// 	"refresh_token",                   // Tên cookie
	// 	"",                                // Giá trị
	// 	0,                                 // Thời gian sống (giây) - ví dụ: 30 ngày
	// 	config.ENV.CookieSetting.EndPoint, // Chỉ gửi cookie khi gọi endpoint này
	// 	config.ENV.CookieSetting.Domain,   // Domain (nếu deploy, thay bằng domain của bạn)
	// 	true,                              // Secure: false nếu test HTTP, true nếu HTTPS
	// 	true,                              // HttpOnly: ✅ bảo vệ khỏi XSS
	// )

	ctx.JSON(http.StatusOK, gin.H{"status": "success"})
}
func (ac *AuthController) ReFreshTokenHandler(ctx *gin.Context) {
	claims, err := utils.GetClaims(ctx)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := utils.JWT.GenerateAccessToken(claims.Subject)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}

func (ac *AuthController) ListSessionsHandler(ctx *gin.Context) {
	userIdRaw, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "không thể lấy email từ context"})
		return
	}

	user_id, ok := userIdRaw.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "email trong context không phải kiểu string"})
		return
	}
	sessions, err := ac.Service.GetUserSessions(ctx, user_id)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"sessions": sessions})
}

func (ac *AuthController) LogoutSessionHandler(ctx *gin.Context) {
	userIdRaw, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "không thể lấy email từ context"})
		return
	}

	user_id, ok := userIdRaw.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "email trong context không phải kiểu string"})
		return
	}

	jti := ctx.Param("jti")

	err := ac.Service.RevokeSession(ctx, user_id, jti)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"message": "Đăng xuất phiên thành công"})
}
