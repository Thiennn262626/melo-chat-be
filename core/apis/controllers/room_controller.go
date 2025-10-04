package controllers

import (
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/helpers"
	"melo-chat-be/core/utils"
	"net/http"
	"strconv"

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

func (c *RoomController) CreateRoomHandler(ctx *gin.Context) {
	meID := ctx.GetString("user_id")
	var req entities.CreateRoomRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BIND_QUERY, "", "bad body")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	// đảm bảo me có trong participant_ids
	found := false
	for _, id := range req.ParticipantIDs {
		if id == meID {
			found = true
			break
		}
	}
	if !found {
		req.ParticipantIDs = append(req.ParticipantIDs, meID)
	}

	room, err := c.Service.CreateRoom(ctx.Request.Context(), req)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, room)
	ctx.JSON(http.StatusOK, resp)
}

func (c *RoomController) ListMyRoomsHandler(ctx *gin.Context) {
	meID := ctx.GetString("user_id")
	skip, _ := strconv.Atoi(ctx.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	page, err := c.Service.ListRoomsOfUser(ctx.Request.Context(), meID, skip, limit)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, page)
	ctx.JSON(http.StatusOK, resp)
}
