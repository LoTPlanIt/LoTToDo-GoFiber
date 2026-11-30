package gormx

import (
	"errors"

	"gorm.io/gorm"
)

func IsDuplicate(err error) bool { return errors.Is(err, gorm.ErrDuplicatedKey) }
