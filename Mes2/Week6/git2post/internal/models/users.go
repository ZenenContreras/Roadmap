package models

import "time"

type Users struct {
	ID int  `json:"id"`
	Name string `json:"name"`
	Email string `json:"email"`
	Is_active bool `json:"is_active"`
	Created_at time.Time `json:"created_at"`
}
