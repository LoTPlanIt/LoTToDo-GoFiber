package authhttp

import (
	authport "LoTToDo-GoFiber/internal/application/auth/port"
)

type LegacyRegisterResponse struct {
	Status bool   `json:"status"`
	Token  string `json:"token"`
}

func toLegacyRegisterResponse(s bool, t *authport.AccessToken) LegacyRegisterResponse {
	return LegacyRegisterResponse{Status: s, Token: t.Token}
}

type LegacyLoginResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
}

func toLegacyLoginResponse(m string, t *authport.AccessToken) LegacyLoginResponse {
	return LegacyLoginResponse{Message: m, Token: t.Token}
}
