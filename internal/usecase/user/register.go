package user

import (
	"context"

	"tiktuk/internal/domain/user"
)

type RegisterInput struct {
	PhoneNumber string
	Username    string
	// Password ? 生产环境如何安全的存储这个password? 以及是否应该在这里处理
}

func (uc *UserUC) ValidateAndRegister(ctx context.Context, r RegisterInput) error {
	phone, err := user.NewPhone(r.PhoneNumber)
	if err != nil {
		return err
	}
	u, err := user.Register(phone, r.Username)
	if err != nil {
		return err
	}
	err = uc.repo.Save(ctx, u)
	if err != nil {
		return err
	}
	return nil
}
