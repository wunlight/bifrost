package auth

import "time"

type RegisterPayload struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}
