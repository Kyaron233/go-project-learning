package user

import (
	"context"
	"errors"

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

// 西八的我又犯了领域泄露而不是使用PO的老毛病....
// 复用 userPO 映射整行并还原为领域对象，不必为单个查询接口另建小 PO；上层按需从 User 取字段即可。
// 提醒：不是用 Select，而是用 Where + First（Select 只用来指定查询列，不能写完整 SQL）。
func (ur *userRepo) FindByID(ctx context.Context, id uint64) (*userDM.User, error) {
	po, err := gorm.G[userPO](ur.gormdb).Where("id = ?", id).First(ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, userDM.ErrUserNotFound
		}
		return nil, err
	}
	return toDomain(po), nil
}

func NewUserRepo(db *gorm.DB) userDM.Repo {
	if db == nil {
		panic("NewUserRepo: db is nil")
	}
	return &userRepo{
		gormdb: db,
	}
}
