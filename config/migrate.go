package config

import "github.com/piyush/go-gin-gorm-crud/models"

func MigrateAllModels() []interface{} {
	return []interface{}{
		&models.User{},
		// &Role{},
		// &Order{},
		// &Product{},
	}
}
