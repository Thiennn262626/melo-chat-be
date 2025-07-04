package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserController struct {
}

var InstanceUserController = &UserController{}

func (c *UserController) GetMyProfile(ctx *gin.Context) {
	user, exits := ctx.Get("user")
	if !exits {
		ctx.JSON(http.StatusInternalServerError, gin.H{"errors": "không thể lấy user từ context"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"user": user})
	return
}
