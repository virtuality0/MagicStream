package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/virtuality0/magic-stream/server/magic-stream/controllers"
)

func SetupUnProtectedRoutes(router *gin.Engine) {
	router.GET("/movies", controllers.GetMovies())
	router.POST("/users/register", controllers.RegisterUser())
	router.POST("/users/login", controllers.Login())
}
