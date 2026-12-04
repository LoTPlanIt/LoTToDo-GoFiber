package security

import (
	"LoTToDo-GoFiber/internal/application/auth/port"
	authdomain "LoTToDo-GoFiber/internal/domain/auth"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const jwtIssuer = "lotodo-gofiber"

// JWT implement ทั้ง TokenIssuer และ TokenVerifier (HS256)
type JWT struct {
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

var (
	_ port.TokenIssuer   = (*JWT)(nil)
	_ port.TokenVerifier = (*JWT)(nil)
)

func NewJWT(secret string, ttl time.Duration) *JWT {
	return &JWT{secret: []byte(secret), ttl: ttl, now: time.Now}
}

// Verify implements [port.TokenVerifier].
func (j *JWT) Verify(token string) (userID uint, err error) {
	var claims jwt.RegisteredClaims
	tok, err := jwt.ParseWithClaims(
		token,
		&claims,
		func(*jwt.Token) (any, error) { return j.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // กันโจมตี alg=none / สลับ algorithm
		jwt.WithIssuer(jwtIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(j.now),
	)
	if err != nil || !tok.Valid {
		return 0, authdomain.ErrInvalidToken
	}

	id, err := strconv.ParseUint(claims.Subject, 10, 64)
	if err != nil {
		return 0, authdomain.ErrInvalidToken
	}
	return uint(id), nil
}

// Issue implements [port.TokenIssuer].
func (j *JWT) Issue(userID uint) (port.AccessToken, error) {
	now := j.now()
	exp := now.Add(j.ttl)

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatUint(uint64(userID), 10),
		Issuer:    jwtIssuer,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.secret)
	if err != nil {
		return port.AccessToken{}, fmt.Errorf("sign jwt: %w", err)
	}
	return port.AccessToken{Token: signed, ExpiresAt: exp}, nil
}
