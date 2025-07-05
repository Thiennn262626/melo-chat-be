package controllers

import (
	"melo-chat-be/core/apis/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	Service *services.UserService
}

func (uc *UserController) GetMyProfileHandler(ctx *gin.Context) {
	emailRaw, exists := ctx.Get("email")
	if !exists {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "không thể lấy email từ context"})
		return
	}

	email, ok := emailRaw.(string)
	if !ok {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "email trong context không phải kiểu string"})
		return
	}

	user_profile, err := uc.Service.GetMyProfile(ctx, email)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user_profile)
}
