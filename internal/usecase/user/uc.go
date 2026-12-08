package user

import userDM "tiktuk/internal/domain/user"

type UserUC struct {
	repo userDM.Repo
}

func NewUserUsecase(r userDM.Repo) *UserUC {
	if r == nil {
		panic("NewUserUsecase:Repo为nil")
	}
	return &UserUC{
		repo: r,
	}
}
