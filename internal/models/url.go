package models

import "time"

type URL struct {
	ID           string    `json:"id"`
	OrginalURL   string    `json:"orginal_url"`
	ShortenURL   string    `json:"shorten_url"`
	CreationDate time.Time `json:"creation_date"`
}
