package handlers

import (
	"net/http"
	"strconv"

	"github.com/Divyansh-ji/Blog-app/internals/database"
	"github.com/Divyansh-ji/Blog-app/internals/models"
	"github.com/gin-gonic/gin"
)

func GetAllUsers(c *gin.Context) {
	var user models.User

	if err := database.DB.Find(&user); err != nil {
		c.JSON(404, gin.H{
			"error": "error has been occuredd dued",
		})
		return
	}
	c.JSON(http.StatusBadRequest, gin.H{
		"all the user": user,
	})
}
func GetUserByID(c *gin.Context) {
	var user models.User
	userid := c.Param("id")

	if err := database.DB.First(&user, userid); err != nil {
		c.JSON(404, gin.H{
			"error": "error has been occured"})
		return
	}
	c.JSON(200, gin.H{
		"detail of the users": user,
	})
}
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	idint, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid note ID",
		})
		return
	}
	var usering struct {
		Email    string
		Password string
	}
	if err := c.ShouldBindJSON(&usering); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var user models.User
	if err := database.DB.First(&user, idint).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}
	user.Email = usering.Email
	user.Password = usering.Password

	database.DB.Save(&user)

}
