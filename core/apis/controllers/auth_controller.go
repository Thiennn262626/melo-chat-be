package controllers

import (
	"encoding/json"
	"melo-chat-be/core/apis/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	Service *services.AuthService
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

	token, err := ac.Service.Login(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Sai tài khoản hoặc mật khẩu!"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"token": token})
}
