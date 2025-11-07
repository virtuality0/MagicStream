package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/virtuality0/magic-stream/server/magic-stream/routes"
)

func main() {
	// creates a router with default middlewares, logger and recovery
	router := gin.Default()

	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "Server running successfully")
	})

	routes.SetupUnProtectedRoutes(router)
	routes.SetupProtectedRoutes(router)

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Failed to start server ", err)
	}
}
