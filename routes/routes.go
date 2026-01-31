//package routes
//
//import (
//	"github.com/gin-gonic/gin"
//	"github.com/piyush/go-gin-gorm-crud/controllers"
//)
//
//func UserRoutes(r *gin.Engine, controller *controllers.UserController) {
//	users := r.Group("/users")
//	{
//		users.POST("", controller.CreateUser)       // POST /users
//		users.GET("", controller.GetUsers)          // GET /users
//		users.GET("/:id", controller.GetUser)       // GET /users/:id
//		users.PUT("/:id", controller.UpdateUser)    // PUT /users/:id
//		users.DELETE("/:id", controller.DeleteUser) // DELETE /users/:id
//	}
//}

package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/piyush/go-gin-gorm-crud/controllers"
)

func UserRoutes(r *gin.Engine, controller *controllers.UserController) {
	users := r.Group("/users")
	{
		users.POST("", controller.CreateUser)       // POST /users
		users.GET("", controller.GetUsers)          // GET /users
		users.GET("/:id", controller.GetUser)       // GET /users/:id
		users.PUT("/:id", controller.UpdateUser)    // PUT /users/:id
		users.DELETE("/:id", controller.DeleteUser) // DELETE /users/:id

		// New search route using query parameters
		users.GET("/search", controller.GetByNameAndCity) // GET /users/search?name=Piyush&city=Kolkata
	}
}
