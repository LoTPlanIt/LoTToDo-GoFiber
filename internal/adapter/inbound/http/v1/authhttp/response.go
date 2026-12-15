package authhttp

import (
	authport "LoTToDo-GoFiber/internal/application/auth/port"
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"time"
)

type RegisterResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func toRegisterResponse(u *userdomain.User) RegisterResponse {
	return RegisterResponse{ID: u.ID, Username: u.Username, Email: u.Email, CreatedAt: u.CreatedAt}
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

func toLoginResponse(t *authport.AccessToken) LoginResponse {
	secs := max(int64(time.Until(t.ExpiresAt).Seconds()), 0)
	return LoginResponse{AccessToken: t.Token, TokenType: "Bearer", ExpiresIn: secs}
}
