package config

//
//import (
//	"errors"
//	"fmt"
//	"log"
//
//	"github.com/golang-migrate/migrate/v4"
//	"github.com/golang-migrate/migrate/v4/database/postgres"
//)
//
//func RollbackMigration() {
//	driver, err := postgres.WithInstance(DB, &postgres.Config{})
//	if err != nil {
//		log.Fatal("Failed to create migrate driver:", err)
//	}
//
//	m, err := migrate.NewWithDatabaseInstance(
//		"file://./migrations",
//		"postgres",
//		driver,
//	)
//	if err != nil {
//		log.Fatal("Migration initialization failed:", err)
//	}
//
//	// Steps(-1) rolls back exactly 1 migration version
//	if err := m.Steps(-1); err != nil {
//		if errors.Is(err, migrate.ErrNoChange) {
//			fmt.Println("No migrations to rollback.")
//			return
//		}
//		log.Fatal("Rollback failed:", err)
//	}
//
//	fmt.Println("Rolled back 1 version successfully ⏪")
//}
