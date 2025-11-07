package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	controller "github.com/virtuality0/magic-stream/server/magic-stream/controllers"
)

func main() {
	// creates a router with default middlewares, logger and recovery
	router := gin.Default()

	router.GET("/hello", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "Hello, magic stream movies.")
	})

	router.GET("/movies", controller.GetMovies())
	router.GET("/movies/:imdb_id", controller.GetMovieByImdbId())
	router.POST("/movies", controller.AddMovie())
	router.POST("/users", controller.RegisterUser())
	router.POST("/users/login", controller.Login())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server ", err)
	}
}
