package main

import (
	"api-go/database"
	"api-go/models"
	"api-go/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()
	database.DB.AutoMigrate(&models.User{})

	r := gin.Default()
	routes.UserRoutes(r)

	r.Run(":8080")
}
