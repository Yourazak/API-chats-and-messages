package handler

import (
	"net/http"
	"strconv"

	"chat-api/internal/service"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService service.ChatService
}

func NewChatHandler(chatService service.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
	}
}

type CreateChatRequest struct {
	Title string `json:"title" binding:"required"`
}

func (h *ChatHandler) CreateChat(c *gin.Context) {
	var req CreateChatRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		Error(c, http.StatusBadRequest, err)
		return
	}

	chat, err := h.chatService.CreateChat(req.Title)
	if err != nil {
		c.Error(err)
		return
	}

	Created(c, chat)
}

func (h *ChatHandler) GetChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Error(c, http.StatusBadRequest, gin.Error{
			Err:  err,
			Type: gin.ErrorTypePublic,
			Meta: "ID должен быть числом",
		})
		return
	}

	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		limit, err = strconv.Atoi(limitStr)
		if err != nil || limit < 1 {
			Error(c, http.StatusBadRequest, gin.Error{
				Err:  err,
				Type: gin.ErrorTypePublic,
				Meta: "limit должен быть положительным числом",
			})
			return
		}
	}

	chat, err := h.chatService.GetChat(id, limit)
	if err != nil {
		c.Error(err)
		return
	}

	Success(c, chat)
}

func (h *ChatHandler) DeleteChat(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		Error(c, http.StatusBadRequest, gin.Error{
			Err:  err,
			Type: gin.ErrorTypePublic,
			Meta: "ID должен быть числом",
		})
		return
	}

	if err := h.chatService.DeleteChat(id); err != nil {
		c.Error(err)
		return
	}

	NoContent(c)
}
