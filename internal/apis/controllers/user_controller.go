package controllers

import (
	"melo-chat-be/internal/apis/services"
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/utils"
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
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	userProfile, err := uc.Service.GetMyProfile(ctx, meID)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, err.Error(), "")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, userProfile)
	ctx.JSON(http.StatusOK, resp)
}

func (uc *UserController) SearchUsersHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	q := strings.TrimSpace(ctx.DefaultQuery("q", ""))
	skip, _ := strconv.Atoi(ctx.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	page, err := uc.Service.SearchPeople(ctx.Request.Context(), meID, q, skip, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError,
			utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error"))
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, page))
}

func (uc *UserController) CheckAuthHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, nil))
}
