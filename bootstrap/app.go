package bootstrap

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/piyush/go-gin-gorm-crud/config"
	"github.com/piyush/go-gin-gorm-crud/controllers"
	"github.com/piyush/go-gin-gorm-crud/routes"
	"github.com/piyush/go-gin-gorm-crud/services"
)

func InitializeApp(r *gin.Engine) {
	initializeDatabase()
	initializeRoutes(r)
}

func initializeDatabase() {
	config.ConnectDatabase()

	if config.IsDev() {
		autoMigrate()
	}
}

func autoMigrate() {
	if err := config.DB.AutoMigrate(config.MigrateAllModels()...); err != nil {
		log.Fatal("auto migration failed:", err)
	}
}

func initializeRoutes(r *gin.Engine) {
	userService := services.NewUserService()
	userController := controllers.NewUserController(userService)
	routes.UserRoutes(r, userController)
}
