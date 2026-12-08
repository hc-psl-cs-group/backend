package model

import (
	"context"

	"gorm.io/gorm"
)

func (db *DBConnector) GetUserByUsername(username string) (User, error) {
	return gorm.G[User](db.DB).Where("username = ?", username).First(context.Background())
}

func (db *DBConnector) GetUser(uid uint) (User, bool) {
	user, err := gorm.G[User](db.DB).Where("id = ?", uid).First(context.Background())
	if err != nil {
		return User{}, false
	}
	return user, true
}

func (db *DBConnector) CheckUserLogin(username string, pass string) (uint, bool) {
	user, err := gorm.G[User](db.DB).Where("username = ? AND pass = ?", username, pass).First(ctx)
	if err != nil {
		return 0, false
	} else {
		return user.ID, true
	}
}

func (db *DBConnector) CreateUser(username string, pass string) (uint, bool) {
	user, exists := db.GetUserByUsername(username)
	if exists != nil {
		user = User{
			Username: username,
			Pass:     pass,
			Group:    "",
		}
		db.DB.Save(&user)
		u, err := db.GetUserByUsername(username)
		if err != nil {
			return 0, false
		}
		return u.ID, true
	} else {
		return 0, false
	}
}

func (db *DBConnector) UpdateUserGroup(uid uint, group string) bool {
	user, exists := db.GetUser(uid)
	if !exists {
		return false
	}
	user.Group = group

	if db.DB.Save(&user).Error != nil {
		return false
	} else {
		return true
	}
}
