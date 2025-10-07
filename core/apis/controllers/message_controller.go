package controllers

import (
	"melo-chat-be/core/apis/services"
	"melo-chat-be/core/entities"
	"melo-chat-be/core/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type MessageController struct {
	Service *services.WSService
}

func NewMessageController(service *services.WSService) *MessageController {
	return &MessageController{Service: service}
}

func (c *MessageController) SendMessageHandler(ctx *gin.Context) {
	meID := ctx.GetString("user_id")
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
