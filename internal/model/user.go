package model

import "time"

type User struct {
	Id          string    `json:"id"`
	ClerkId     string    `json:"clear_id"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}
