package models

import "time"

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	DisplayName  string    `json:"displayName"`
	Website      string    `json:"website"`
	Bio          string    `json:"bio"`
	CreatedAt    time.Time `json:"createdAt"`
}

type Hotel struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	City        string `json:"city"`
	Country     string `json:"country"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

type Review struct {
	ID           int64     `json:"id"`
	HotelID      int64     `json:"hotelId"`
	UserID       int64     `json:"userId"`
	AuthorName   string    `json:"authorName"`
	Rating       int       `json:"rating"`
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	Status       string    `json:"status"`
	PhotoCaption string    `json:"photoCaption"`
	CreatedAt    time.Time `json:"createdAt"`
}

type VulnFlag struct {
	Key       string    `json:"key"`
	Enabled   bool      `json:"enabled"`
	Title     string    `json:"title"`
	Tier      string    `json:"tier"`
	UpdatedAt time.Time `json:"updatedAt"`
}
