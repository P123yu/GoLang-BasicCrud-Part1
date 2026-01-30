//package main
//
//import (
//	"github.com/gin-gonic/gin"
//	"github.com/piyush/go-gin-gorm-crud/config"
//	"github.com/piyush/go-gin-gorm-crud/models"
//	"github.com/piyush/go-gin-gorm-crud/routes"
//)
//
//func main() {
//	r := gin.Default()
//
//	// DB connection
//	config.ConnectDatabase()
//
//	// Auto migrate
//	config.DB.AutoMigrate(&models.User{})
//
//	// Routes
//	routes.UserRoutes(r)
//
//	r.Run(":8080") // localhost:8080
//}

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/piyush/go-gin-gorm-crud/bootstrap"
)

func main() {
	r := gin.Default()
	bootstrap.InitializeApp(r)
	r.Run(":8080")
}
