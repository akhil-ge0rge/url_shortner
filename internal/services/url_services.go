package services

import (
	"time"
	"url-shortner/internal/models"
	"url-shortner/internal/repositories"
	"url-shortner/internal/utils"
)

func CreateURL(original string) string {
	short := utils.GenerateShortURL(original)

	url := models.URL{
		ID:           short,
		OrginalURL:   original,
		ShortenURL:   short,
		CreationDate: time.Now(),
	}

	repositories.Save(url)
	return short
}

func GetURL(id string) (models.URL, error) {
	return repositories.FindByID(id)
}
