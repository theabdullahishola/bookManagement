package model

import (
	"book-management/config"
	"book-management/utils"
	"crypto/rand"
	"errors"

	"gorm.io/gorm"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type User struct {
	UID      string `gorm:"primaryKey"`
	Email    string `binding:"required" json:"Email"`
	Password string `binding:"required" json:"Password"`
}

func GenerateID(length int) (string, error) {
	bytes := make([]byte, length)
	_, err := rand.Read(bytes)
	if err != nil {
		return "", err
	}
	for i, b := range bytes {
		bytes[i] = charset[int(b)%len(charset)]
	}
	return string(bytes), nil
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	for {
		newID, err := GenerateID(8)
		if err != nil {
			return err
		}

		var count int64
		err = tx.Model(&User{}).Where("uid = ?", newID).Count(&count).Error
		if err != nil {
			return err
		}

		if count == 0 {
			u.UID = newID
			break
		}
	}
	return nil
}

func (u *User) NewUser() error {

	hashedpassword, err := utils.HashPassword(u.Password)

	if err != nil {
		return err
	}
	u.Password = hashedpassword
	result := config.DB.Create(&u)

	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (u *User) Validate() error {
	var user User
	result := config.DB.Model(&User{}).Where("Email= ?", u.Email).Find(&user)
	
	if result.Error != nil {
		return result.Error
	}
	u.UID= user.UID

	if !utils.ValidateHash(u.Password, user.Password) {
		return errors.New("invalid credentials")
	}
	return nil
}
