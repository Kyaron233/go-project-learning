package user

import (
	"fmt"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("user.Migrate: db is nil")
	}
	return db.AutoMigrate(&userPO{})
}
