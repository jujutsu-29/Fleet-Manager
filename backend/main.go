package main

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// CORS configuration for Angular frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:8080", "http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	api := router.Group("/api/vehicles")
	{
		api.GET("/", getVehicles)
		api.POST("/", createVehicle)
		api.PUT("/:id", updateVehicle)
		api.DELETE("/:id", deleteVehicle)
	}

	log.Println("Backend running on port 3000")
	router.Run(":3000")
}
