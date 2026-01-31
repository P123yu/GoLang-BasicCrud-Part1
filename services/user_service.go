package services

import "github.com/piyush/go-gin-gorm-crud/models"

type IUserService interface {
	CreateUser(user *models.User) (*models.User, error)
	GetUsers() ([]models.User, error)
	GetUser(id int) (*models.User, error)
	UpdateUser(user *models.User) (*models.User, error)
	DeleteUser(id int) error
	FindByNameAndCity(name, city string) ([]models.User, error)
}
