package userrepo

import (
	"LoTToDo-GoFiber/internal/adapter/outbound/persistence/gorm/gormx"
	"LoTToDo-GoFiber/internal/application/user/port"
	"LoTToDo-GoFiber/internal/domain/user"
	"context"
	"errors"

	"gorm.io/gorm"
)

type UserRepository struct{ db *gorm.DB }

var _ port.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	m := userToModel(u)
	if err := gormx.DB(ctx, r.db).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return user.ErrEmailTaken
		}
		return err
	}
	u.ID, u.CreatedAt = m.ID, m.CreatedAt
	return nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]*user.User, error) {
	var models []UserModel
	if err := gormx.DB(ctx, r.db).Find(&models).Error; err != nil {
		return nil, err
	}

	users := make([]*user.User, 0, len(models))
	for i := range models {
		users = append(users, userToEntity(&models[i]))
	}
	return users, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uint) (*user.User, error) {
	var m UserModel
	if err := gormx.DB(ctx, r.db).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}
	return userToEntity(&m), nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var m UserModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, user.ErrNotFound
		}
		return nil, err
	}
	return userToEntity(&m), nil
}
