package models

import "time"

type User struct {
	userId       string
	createdAt    time.Time
	email        string
	passwordHash string
	username     string
	name         string
	lastName     string
	birthdate    string
	avatarUrl    string
}
