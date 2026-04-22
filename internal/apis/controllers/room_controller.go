package controllers

import (
	"errors"
	"melo-chat-be/internal/apis/services"
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/helpers"
	"melo-chat-be/internal/utils"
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
	meID := ctx.GetString(constants.CtxUserID) // từ middleware
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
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
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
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
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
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

// controllers/room_controller.go
func (c *RoomController) RoomDetailHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	roomHex := ctx.Param("id")
	if roomHex == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "room_id is required", "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	detail, err := c.Service.GetRoomDetail(ctx.Request.Context(), meID, roomHex)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrForbidden):
			ctx.JSON(http.StatusForbidden,
				utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "forbidden", "forbidden"))
		case errors.Is(err, services.ErrNotFound):
			ctx.JSON(http.StatusNotFound,
				utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "room not found", "not_found"))
		default:
			ctx.JSON(http.StatusInternalServerError,
				utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error"))
		}
		return
	}

	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, detail))
}

func (c *RoomController) SearchRoomsHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	q := ctx.DefaultQuery("q", "")
	skip, _ := strconv.Atoi(ctx.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))

	page, err := c.Service.SearchRoomsOfUser(ctx.Request.Context(), meID, q, skip, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error"))
		return
	}
	ctx.JSON(http.StatusOK, utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, page))
}

func (c *RoomController) SetReadRoomHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	roomHex := ctx.Param("id")
	if roomHex == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "room_id is required", "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	room, err := c.Service.SetReadOrUnread(ctx.Request.Context(), meID, roomHex, false)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, room)
	ctx.JSON(http.StatusOK, resp)
}

func (c *RoomController) SetUnreadRoomHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	roomHex := ctx.Param("id")
	if roomHex == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "room_id is required", "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	room, err := c.Service.SetReadOrUnread(ctx.Request.Context(), meID, roomHex, true)
	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, room)
	ctx.JSON(http.StatusOK, resp)
}
