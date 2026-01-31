package services

import (
	"errors"

	"github.com/piyush/go-gin-gorm-crud/models"
	"github.com/piyush/go-gin-gorm-crud/repositories"
)

type UserService struct {
	repo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) IUserService {
	return &UserService{repo: repo}
}

// CreateUser → returns created user
func (s *UserService) CreateUser(user *models.User) (*models.User, error) {
	return s.repo.Create(user)
}

// GetUsers
func (s *UserService) GetUsers() ([]models.User, error) {
	return s.repo.FindAll()
}

// GetUser
func (s *UserService) GetUser(id int) (*models.User, error) {
	user, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return user, nil
}

// UpdateUser → FAIL if user not exists
func (s *UserService) UpdateUser(user *models.User) (*models.User, error) {
	_, err := s.repo.FindByID(user.ID)
	if err != nil {
		return nil, errors.New("user not found")
	}
	return s.repo.Update(user)
}

// DeleteUser
func (s *UserService) DeleteUser(id int) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("user not found")
	}
	return s.repo.Delete(id)
}

func (s *UserService) FindByNameAndCity(name, city string) ([]models.User, error) {
	return s.repo.FindByNameAndCity(name, city)
}
