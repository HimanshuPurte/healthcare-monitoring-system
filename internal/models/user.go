package models

// User represents a user in the database.
type User struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"` // Don't send password hash in JSON responses
}

// AuthRequest is used for both registration and login requests.
type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginResponse is sent back after a successful login.
type LoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
}
