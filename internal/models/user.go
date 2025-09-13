package models

import "time"

type User struct {
	UserID       string    `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	Username     string    `json:"username"`
	Name         string    `json:"name"`
	LastName     string    `json:"last_name"`
	Birthdate    string    `json:"birthdate"`
	AvatarUrl    string    `json:"avatar_url"`
}
