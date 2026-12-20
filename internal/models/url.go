package models

import "time"

type UrlStatus string

const (
	URLStatusActive   UrlStatus = "active"
	URLStatusInactive UrlStatus = "inactive"
	URLStatusExpired  UrlStatus = "expired"
)

type ShortUrl struct {
	ID          string    `json:"-" db:"id"`
	UserId      string    `json:"owner" db:"user_id"`
	ShortCode   string    `json:"shortCode" db:"short_code"`
	OriginalUrl string    `json:"originalUrl" db:"original_url"`
	CreateAt    time.Time `json:"createAt" db:"created_at"`
	ExpiresAt   time.Time `json:"expiresAt" db:"expires_at"`
	Status      UrlStatus `json:"status" db:"status"`
}

type CreateShortUrlRequest struct {
	OriginalUrl string    `json:"originalUrl" validate:"required"`
	ExpiresAt   time.Time `json:"expiresAt"`
}

type CreateShortUrlRespone struct {
	ShortCode string    `json:"shortCode"`
	ShortUrl  string    `json:"shortUrl"`
	Status    UrlStatus `json:"status"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type UpdateShortUrlRequest struct {
	Status    UrlStatus `json:"status"`
	ExpiresAt time.Time `json:"expiresAt"`
}
