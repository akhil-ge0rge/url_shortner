package repositories

import (
	"errors"
	"url-shortner/internal/models"
)

var urlDB = make(map[string]models.URL)

func Save(url models.URL) {
	urlDB[url.ID] = url
}

func FindByID(id string) (models.URL, error) {
	url, ok := urlDB[id]
	if !ok {
		return models.URL{}, errors.New("not found")
	}
	return url, nil
}
