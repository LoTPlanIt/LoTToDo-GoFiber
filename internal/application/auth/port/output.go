package port

import (
	userdomain "LoTToDo-GoFiber/internal/domain/user"
	"context"
)

// UserStore คือ port แคบๆ ที่ auth ต้องการจากที่เก็บข้อมูลผู้ใช้
// userrepo เป็นตัว implement
type UserStore interface {
	Create(ctx context.Context, u *userdomain.User) error
	FindByUsername(ctx context.Context, username string) (*userdomain.User, error)
	FindByEmail(ctx context.Context, email string) (*userdomain.User, error)
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Matches(hash, plain string) bool
}

type TokenIssuer interface {
	Issue(userID uint) (AccessToken, error)
}

// TokenVerifier ใช้โดย middleware/auth.go
type TokenVerifier interface {
	Verify(token string) (userID uint, err error)
}
