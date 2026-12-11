package domain

import (
	"errors"
	"time"
)

var ErrPostNotFound = errors.New("post not found")

type Post struct {
	ID        string
	Title     string
	Text      string
	Author    string
	ColorCode string
	X         float64
	Y         float64
	CreatedAt time.Time
}
