package controllers

import (
	"errors"
	"melo-chat-be/internal/apis/services"
	"melo-chat-be/internal/constants"
	"melo-chat-be/internal/entities"
	"melo-chat-be/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MessageController struct {
	Service *services.WSService
}

func NewMessageController(service *services.WSService) *MessageController {
	return &MessageController{Service: service}
}

func (c *MessageController) SendMessageHandler(ctx *gin.Context) {
	meID := ctx.GetString(constants.CtxUserID)
	if meID == "" {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, constants.CtxUserID, "bad_request")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}
	var req entities.SendMessageRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_BIND_QUERY, "", "bad body")
		ctx.JSON(http.StatusBadRequest, resp)
		return
	}

	members, err := c.Service.SaveMessage(ctx.Request.Context(), meID, req) // bạn implement: trả list memberId

	if err != nil {
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "not_found")
		ctx.JSON(http.StatusNotFound, resp)
		return
	}
	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, members)
	ctx.JSON(http.StatusOK, resp)
}

func (c *MessageController) GetMessageByRoomIdHandler(ctx *gin.Context) {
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

	beforeSeq, _ := strconv.ParseInt(ctx.DefaultQuery("before_seq", "0"), 10, 64)
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	page, err := c.Service.GetMessages(ctx.Request.Context(), meID, roomHex, beforeSeq, limit)
	if err != nil {
		// phân biệt lỗi quyền/không tìm thấy vs lỗi khác
		if errors.Is(err, services.ErrForbidden) {
			resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "forbidden", "forbidden")
			ctx.JSON(http.StatusForbidden, resp)
			return
		}
		if errors.Is(err, services.ErrNotFound) {
			resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, "room not found", "not_found")
			ctx.JSON(http.StatusNotFound, resp)
			return
		}
		resp := utils.BuildResponseFailed(entities.MESSAGE_FAILED_NOT_FOUND, err.Error(), "server_error")
		ctx.JSON(http.StatusInternalServerError, resp)
		return
	}

	resp := utils.BuildResponseSuccess(entities.MESSAGE_SUCCESS, page)
	ctx.JSON(http.StatusOK, resp)
}
