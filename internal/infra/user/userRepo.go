package user

import (
	"context"

	userDM "tiktuk/internal/domain/user"

	"gorm.io/gorm"
)

type userRepo struct {
	gormdb *gorm.DB
}

func (ur *userRepo) Save(ctx context.Context, u *userDM.User) error {
	r := toPO(u)
	err := gorm.G[userPO](ur.gormdb).Create(ctx, &r)
	if err != nil {
		return err
	}
	u.ID = r.ID
	return nil
}

func NewUserRepo(db *gorm.DB) userDM.Repo {
	if db == nil {
		panic("NewUserRepo: db is nil")
	}
	return &userRepo{
		gormdb: db,
	}
}
