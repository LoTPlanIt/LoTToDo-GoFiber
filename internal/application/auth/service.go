package auth

import (
	"LoTToDo-GoFiber/internal/application/auth/port"
	authdomain "LoTToDo-GoFiber/internal/domain/auth"
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"context"
	"errors"
	"fmt"
	"strings"
)

type Service struct {
	users     port.UserStore
	hasher    port.PasswordHasher
	tokens    port.TokenIssuer
	dummyHash string // ใช้ compare ตอนไม่พบ user เพื่อให้เวลาตอบใกล้เคียงกัน
}

var _ port.AuthService = (*Service)(nil)

func NewService(users port.UserStore, hasher port.PasswordHasher, tokens port.TokenIssuer) (*Service, error) {
	dummy, err := hasher.Hash("dummy-password-for-timing")
	if err != nil {
		return nil, fmt.Errorf("init dummy hash: %w", err)
	}
	return &Service{users: users, hasher: hasher, tokens: tokens, dummyHash: dummy}, nil
}

// Login implements [port.AuthService].
func (s *Service) Login(ctx context.Context, cmd port.LoginCommand) (*port.AccessToken, error) {
	u, err := s.findByIdentifier(ctx, cmd.Identifier)
	if err != nil {
		if errors.Is(err, userdomain.ErrNotFound) {
			s.hasher.Matches(s.dummyHash, cmd.Password) // ทิ้งผล แค่ให้ใช้เวลาเท่ากัน
			return nil, authdomain.ErrInvalidCredentials
		}
		return nil, err
	}

	if !s.hasher.Matches(u.Password, cmd.Password) {
		return nil, authdomain.ErrInvalidCredentials
	}

	tok, err := s.tokens.Issue(u.ID)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}
	return &tok, nil
}
func (s *Service) findByIdentifier(ctx context.Context, identifier string) (*userdomain.User, error) {
	id := strings.ToLower(strings.TrimSpace(identifier))
	if strings.Contains(id, "@") {
		return s.users.FindByEmail(ctx, id)
	}
	return s.users.FindByUsername(ctx, id)
}

// Register implements [port.AuthService].
func (s *Service) Register(ctx context.Context, cmd port.RegisterCommand) (*userdomain.User, error) {
	username, err := userdomain.ParseUsername(cmd.Username)
	if err != nil {
		return nil, err
	}

	hash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	u := &userdomain.User{
		Username: username,
		Email:    cmd.Email,
		Password: hash,
	}

	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil

}
