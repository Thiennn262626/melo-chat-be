package controllers

import (
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/helpers"
	"melo-chat-be/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RoomController struct {
	Service *services.RoomService
}

func NewRoomController(service *services.RoomService) *RoomController {
	return &RoomController{Service: service}
}
func (c *RoomController) CheckDMExistHandler(ctx *gin.Context) {
	meID := ctx.GetString("user_id") // từ middleware
	other := ctx.Query("other_id")
	if other == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BIND_QUERY, "", "other_id required")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	me, err := helpers.Oid(meID)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, err.Error(), "bad me")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	o, err := helpers.Oid(other)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BAD_REQUEST, err.Error(), "bad other")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	room, unread, err := c.Service.FindDMRoom(ctx.Request.Context(), me, o)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, room.WithUnread(unread))
	ctx.JSON(http.StatusOK, resp)
}
