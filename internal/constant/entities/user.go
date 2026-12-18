package entities

import "time"

type User struct {
	ID           int64
	Name         string
	Email        string
	PasswordHash string
	Age          *int32
	Role         string
	IsActive     bool
	CreatedAt    time.Time
}
