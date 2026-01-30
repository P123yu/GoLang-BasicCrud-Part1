// DELETE THIS FILE
package services

import "github.com/piyush/go-gin-gorm-crud/models"

type IUserService interface {
	CreateUser(user *models.User) error
	GetUsers() ([]models.User, error)
	GetUser(id uint) (*models.User, error)
	UpdateUser(user *models.User) error
	DeleteUser(id uint) error
}
