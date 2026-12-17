package user

import (
	"regexp"
	"strings"
)

const (
	UsernameMinLen = 3
	UsernameMaxLen = 30
)

var usernameRe = regexp.MustCompile(`^[a-z0-9_.]{3,30}$`)

func ParseUsername(raw string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if !usernameRe.MatchString(s) {
		return "", ErrInvalidUsername
	}
	return s, nil
}
