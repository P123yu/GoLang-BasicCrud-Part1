package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/piyush/go-gin-gorm-crud/controllers"
)

func UserRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.POST("/users", controllers.CreateUser)
	api.GET("/users", controllers.GetUsers)
	api.GET("/users/:id", controllers.GetUserById)
	api.PUT("/users/:id", controllers.UpdateUser)
	api.DELETE("/users/:id", controllers.DeleteUser)
}
