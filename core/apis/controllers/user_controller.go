package controllers

import (
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/utils"
	"net/http"
	"strconv"
	"strings"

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
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_INTERNAL, "không thể lấy email từ context", "không thể lấy email từ context")
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}

	user_id, ok := userIdRaw.(string)
	if !ok {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_INTERNAL, "email trong context không phải kiểu string", "email trong context không phải kiểu string")
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}

	user_profile, err := uc.Service.GetMyProfile(ctx, user_id)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, err.Error(), "")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, user_profile)
	ctx.JSON(http.StatusOK, resp)
}

func (u *UserController) SearchUsersHandler(c *gin.Context) {
	meID := c.GetString("user_id")
	q := strings.TrimSpace(c.DefaultQuery("q", ""))
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	page, err := u.Service.SearchPeople(c.Request.Context(), meID, q, skip, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError,
			utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error"))
		return
	}
	c.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, page))
}

func (u *UserController) CheckAuthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, nil))
}
