package user

import "context"

type MaskedUserInfo struct {
	PhoneNumber string `json:"phone_number"`
	// TODO: 到时候加上这个avatar 头像 Avatar string // 给一个图床的地址
	Username string `json:"username"`
}

func (uc *UserUC) GetMaskedInfo(ctx context.Context, id uint64) (MaskedUserInfo, error) {
	u, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return MaskedUserInfo{}, err
	}
	maskedPhone, err := u.Phone.Masked()
	if err != nil {
		return MaskedUserInfo{}, err
	}
	return MaskedUserInfo{
		PhoneNumber: maskedPhone,
		Username:    u.Username,
	}, nil
}
