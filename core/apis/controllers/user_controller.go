package controllers

import (
	"melo-chat-be/core/apis/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	Service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{Service: service}
}

func (uc *UserController) GetMyProfileHandler(ctx *gin.Context) {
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

	user_profile, err := uc.Service.GetMyProfile(ctx, user_id)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, user_profile)
}
