package routes

import (
	"net/http"
	"url-shortner/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Server running 🚀",
		})
	})

	r.POST("/shorten", handlers.ShortenURLHandler)
	r.GET("/redirect/:id", handlers.RedirectHandler)
}
