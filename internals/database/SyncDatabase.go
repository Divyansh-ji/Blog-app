package database

import "github.com/Divyansh-ji/Blog-app/internals/models"

func SyncDatabase() {
	DB.AutoMigrate(&models.User{}, &models.Post{}, &models.Comment{}, &models.RefreshToken{})
}
