package handlers

import (
	"net/http"
	"url-shortner/internal/services"

	"github.com/gin-gonic/gin"
)

func ShortenURLHandler(ctx *gin.Context) {
	var body struct {
		URL string `json:"url"`
	}

	if err := ctx.BindJSON(&body); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	short := services.CreateURL(body.URL)

	ctx.JSON(http.StatusOK, gin.H{
		"short_url": short,
	})
}

func RedirectHandler(ctx *gin.Context) {
	id := ctx.Param("id")

	url, err := services.GetURL(id)
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	ctx.Redirect(http.StatusFound, url.OrginalURL)
}
