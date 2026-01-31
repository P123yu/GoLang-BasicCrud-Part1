package bootstrap

import (
	"github.com/gin-gonic/gin"
	"github.com/piyush/go-gin-gorm-crud/config"
	"github.com/piyush/go-gin-gorm-crud/controllers"
	"github.com/piyush/go-gin-gorm-crud/repositories"
	"github.com/piyush/go-gin-gorm-crud/routes"
	"github.com/piyush/go-gin-gorm-crud/services"
)

func InitializeApp(r *gin.Engine) {
	initializeDatabase()
	initializeRoutes(r)
}

func initializeDatabase() {
	config.ConnectDatabase()

	//if config.IsDev() {
	autoMigrate()
	//}
}

func autoMigrate() {
	config.RunMigrations()
	//if err := config.DB.AutoMigrate(config.MigrateAllModels()...); err != nil {
	//	log.Fatal("auto migration failed:", err)
	//}
}

func initializeRoutes(r *gin.Engine) {
	userRepo := repositories.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userController := controllers.NewUserController(userService)

	routes.UserRoutes(r, userController)
}

//
//func initializeRoutes(r *gin.Engine) {
//	userService := services.NewUserService()
//	userController := controllers.NewUserController(userService)
//	routes.UserRoutes(r, userController)
//}
