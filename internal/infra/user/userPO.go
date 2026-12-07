package user

import (
	"time"

	userDM "tiktuk/internal/domain/user"
)

type userPO struct {
	ID           uint64 `gorm:"primaryKey"`
	PhoneRegion  string `gorm:"size:16;not null"`
	PhoneNumber  string `gorm:"size:32;not null;uniqueIndex"`
	PhoneCarrier string `gorm:"size:16;not null"`
	Username     string `gorm:"size:64;not null"`
	Banned       bool   `gorm:"not null"`
	AllowPublish bool   `gorm:"not null"`
	AllowComment bool   `gorm:"not null"`
	AllowIM      bool   `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (userPO) TableName() string {
	return "users"
}

func toPO(u *userDM.User) userPO {
	if u == nil {
		return userPO{}
	}
	return userPO{
		ID:           u.ID,
		PhoneRegion:  string(u.Phone.Region),
		PhoneNumber:  u.Phone.Number,
		PhoneCarrier: string(u.Phone.Carrier),
		Username:     u.Username,
		Banned:       u.Status.Banned,
		AllowPublish: u.Status.AllowPublish,
		AllowComment: u.Status.AllowComment,
		AllowIM:      u.Status.AllowIM,
	}
}

func toDomain(po userPO) *userDM.User {
	phone := userDM.Phone{
		Region:  userDM.Region(po.PhoneRegion),
		Number:  po.PhoneNumber,
		Carrier: userDM.Carrier(po.PhoneCarrier),
	}
	status := userDM.Status{
		Banned:       po.Banned,
		AllowPublish: po.AllowPublish,
		AllowComment: po.AllowComment,
		AllowIM:      po.AllowIM,
	}
	return userDM.ReconstructUser(po.ID, phone, po.Username, status)
}
