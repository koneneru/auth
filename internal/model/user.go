package model

import "time"

type User struct {
	ID           uint64
	Login        string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewUser(login, email, passwordHash string) User {
	now := time.Now()
	return User{
		ID:           0,
		Login:        login,
		Email:        email,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

type Register struct {
	Login    string
	Email    string
	Password string
}

type Login struct {
	LoginOrEmail string
	Password     string
}
