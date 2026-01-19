package handler

import (
	"net/http"
	"strconv"

	"chat-api/internal/service"

	"github.com/gin-gonic/gin"
)

type MessageHandler struct {
	messageService service.MessageService
}

func NewMessageHandler(messageService service.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

type CreateMessageRequest struct {
	Text string `json:"text" binding:"required"`
}

func (h *MessageHandler) CreateMessage(c *gin.Context) {
	chatID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Error(c, http.StatusBadRequest, gin.Error{
			Err:  err,
			Type: gin.ErrorTypePublic,
			Meta: "ID чата должен быть числом",
		})
		return
	}

	var req CreateMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}

	message, err := h.messageService.CreateMessage(chatID, req.Text)
	if err != nil {
		c.Error(err)
		return
	}

	Created(c, message)
}
