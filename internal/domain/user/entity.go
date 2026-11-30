package user

import (
	"strings"
	"time"
)

// User คือ entity ของ domain ไม่มี tag ของ GORM/JSON
type User struct {
	ID        uint
	Name      string
	Email     string
	Password  string // hashed
	CreatedAt time.Time
}

func New(name, email, hashedPassword string) (*User, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if name == "" {
		return nil, ErrInvalidName
	}
	if !strings.Contains(email, "@") {
		return nil, ErrInvalidEmail
	}
	return &User{Name: name, Email: email, Password: hashedPassword}, nil
}
