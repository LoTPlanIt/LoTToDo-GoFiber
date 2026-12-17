package user

import (
	"strings"
	"time"
)

// User คือ entity ของ domain ไม่มี tag ของ GORM/JSON
type User struct {
	ID        uint
	Username  string
	Email     string
	Password  string // hashed
	CreatedAt time.Time
}

func New(username, email, hashedPassword string) (*User, error) {
	username = strings.TrimSpace(username)
	email = strings.ToLower(strings.TrimSpace(email))

	if username == "" {
		return nil, ErrInvalidUsername
	}
	if !strings.Contains(email, "@") {
		return nil, ErrInvalidEmail
	}
	return &User{Username: username, Email: email, Password: hashedPassword}, nil
}
