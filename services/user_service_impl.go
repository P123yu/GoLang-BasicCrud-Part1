package services

import (
	"errors"

	"github.com/piyush/go-gin-gorm-crud/config"
	"github.com/piyush/go-gin-gorm-crud/models"
)

// UserService handles user database operations
type UserService struct{}

// NewUserService returns a new UserService
func NewUserService() IUserService {
	return &UserService{}
}

// CreateUser creates a new user
func (s *UserService) CreateUser(user *models.User) error {
	return config.DB.Create(user).Error
}

// GetUsers retrieves all users
func (s *UserService) GetUsers() ([]models.User, error) {
	var users []models.User
	err := config.DB.Find(&users).Error
	return users, err
}

// GetUser retrieves a single user by ID
func (s *UserService) GetUser(id uint) (*models.User, error) {
	var user models.User
	err := config.DB.First(&user, id).Error
	if err != nil {
		return nil, errors.New("user not found")
	}
	return &user, nil
}

// UpdateUser updates an existing user
func (s *UserService) UpdateUser(user *models.User) error {
	return config.DB.Save(user).Error
}

// DeleteUser deletes a user by ID
func (s *UserService) DeleteUser(id uint) error {
	var user models.User
	if err := config.DB.First(&user, id).Error; err != nil {
		return errors.New("user not found")
	}
	return config.DB.Delete(&user).Error
}
