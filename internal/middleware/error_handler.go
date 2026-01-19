package middleware

import (
	"net/http"

	"chat-api/internal/domain"
	"chat-api/internal/handler"
	"chat-api/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err

			switch e := err.(type) {
			case domain.ValidationError:
				handler.Error(c, http.StatusBadRequest, e)
			case domain.NotFoundError:
				handler.Error(c, http.StatusNotFound, e)
			default:
				logger.Log.WithFields(logrus.Fields{
					"error":  err.Error(),
					"path":   c.Request.URL.Path,
					"method": c.Request.Method,
				}).Error("Internal server error")

				handler.Error(c, http.StatusInternalServerError,
					gin.Error{
						Err:  err,
						Type: gin.ErrorTypePrivate,
					})
			}
		}
	}
}
