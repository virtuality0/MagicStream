package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/virtuality0/magic-stream/server/magic-stream/controllers"
	"github.com/virtuality0/magic-stream/server/magic-stream/middlewares"
)

func SetupProtectedRoutes(router *gin.Engine) {
	router.Use(middlewares.Auth())

	router.GET("/movies/:imdb_id", controllers.GetMovieByImdbId())
	router.POST("/movies", controllers.AddMovie())
	router.PATCH("/movies/updateMovieReview/:imdb_id", controllers.UpdateMovieReview())
	router.GET("/movies/getRecommendedMovies", controllers.GetRecommendedMovies())
}
