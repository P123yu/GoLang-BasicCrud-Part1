//package config
//
//import "github.com/piyush/go-gin-gorm-crud/models"
//
//func MigrateAllModels() []interface{} {
//	return []interface{}{
//		&models.User{},
//		// &Role{},
//		// &Order{},
//		// &Product{},
//	}
//}

package config

import (
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations() {
	driver, err := postgres.WithInstance(DB, &postgres.Config{})
	if err != nil {
		log.Fatal("Failed to create migrate driver:", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://./migrations", // path to migrations folder
		"postgres",            // database name
		driver,
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("Migration up failed:", err)
	}

	fmt.Println("Migrations applied successfully ✅")
}
