package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chat-api/internal/config"
	"chat-api/internal/domain"
	"chat-api/internal/handler"
	"chat-api/internal/middleware"
	"chat-api/internal/repository"
	"chat-api/internal/service"
	"chat-api/pkg/logger"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	logger.Init(cfg.LogLevel)

	db, err := repository.NewDatabase(cfg)
	if err != nil {
		logger.Log.Fatalf("Не удалось подключиться к БД: %v", err)
	}
	defer db.Close()

	logger.Log.Info("Подключение к БД установлено")

	if err := db.AutoMigrate(&domain.Chat{}, &domain.Message{}); err != nil {
		logger.Log.Warnf("Не удалось выполнить AutoMigrate: %v", err)
	}

	chatRepo := repository.NewChatRepository(db.DB)
	messageRepo := repository.NewMessageRepository(db.DB)

	chatService := service.NewChatService(chatRepo, messageRepo)
	messageService := service.NewMessageService(messageRepo, chatRepo)

	chatHandler := handler.NewChatHandler(chatService)
	messageHandler := handler.NewMessageHandler(messageService)

	if cfg.LogLevel == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.ErrorHandler())

	api := router.Group("/api/v1")
	{
		api.POST("/chats", chatHandler.CreateChat)
		api.GET("/chats/:id", chatHandler.GetChat)
		api.DELETE("/chats/:id", chatHandler.DeleteChat)

		api.POST("/chats/:id/messages", messageHandler.CreateMessage)
	}

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Unix(),
		})
	})

	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"name":    "Chat API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		logger.Log.Infof("Сервер запущен на порту %s", cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatalf("Ошибка запуска сервера: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Останавливаем сервер...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Log.Fatalf("Принудительная остановка сервера: %v", err)
	}

	logger.Log.Info("Сервер остановлен")
}
