package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"password_hash"`
	UserName     string    `json:"username"`
	Name         string    `json:"name"`
	LastName     string    `json:"last_name"`
	Birthdate    string    `json:"birthdate"`
	CreatedAt    time.Time `json:"created_at"`
}
