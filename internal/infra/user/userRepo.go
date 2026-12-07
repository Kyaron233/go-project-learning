package user

import (
	"context"

	"tiktuk/internal/domain/user"
	userDM "tiktuk/internal/domain/user"

	"gorm.io/gorm"
)

type UserRepo struct {
	Gormdb *gorm.DB
}

func (ur *UserRepo) Save(ctx context.Context, u *userDM.User) error {
	return nil // 占个位置先
}

func NewUserRepo(db *gorm.DB) user.Repo {
	if db == nil {
		panic("NewUserRepo:repo为空")
	}
	return &UserRepo{
		Gormdb: db,
	}
}
