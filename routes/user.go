package routes

import (
	"api-go/database"
	"api-go/models"

	"github.com/gin-gonic/gin"
)

func UserRoutes(r *gin.Engine) {

	r.POST("/users", func(c *gin.Context) {
		var user models.User
		if err := c.BindJSON(&user); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		database.DB.Create(&user)
		c.JSON(201, user)
	})

	r.GET("/users", func(c *gin.Context) {
		var users []models.User
		database.DB.Find(&users)
		c.JSON(200, users)
	})

	r.GET("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		var user models.User
		if err := database.DB.First(&user, id).Error; err != nil {
			c.JSON(404, gin.H{"error": "User no encontrado"})
			return
		}
		c.JSON(200, user)
	})

	r.PUT("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		var user models.User
		if database.DB.First(&user, id).Error != nil {
			c.JSON(404, gin.H{"error": "User no encontrado"})
			return
		}

		var input models.User
		c.BindJSON(&input)

		database.DB.Model(&user).Updates(input)
		c.JSON(200, user)
	})

	r.DELETE("/users/:id", func(c *gin.Context) {
		id := c.Param("id")
		database.DB.Delete(&models.User{}, id)
		c.JSON(200, gin.H{"message": "User eliminado"})
	})
}
