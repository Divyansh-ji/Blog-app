package handlers

import (
	"net/http"
	"time"

	"github.com/Divyansh-ji/Blog-app/internals/database"
	"github.com/Divyansh-ji/Blog-app/internals/models"
	"github.com/Divyansh-ji/Blog-app/internals/utils"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// authorization
func SignUp(c *gin.Context) {
	//take the info from the request body
	var users struct {
		Email    string
		Password string
	}
	if err := c.ShouldBind(&users); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(users.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}
	user := models.User{
		Email:    users.Email,
		Password: string(hashed),
	}
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return

	}
	c.JSON(http.StatusCreated, gin.H{"user": user})

}
func Login(c *gin.Context) {
	var users struct {
		Email    string
		Password string
	}
	if err := c.ShouldBindJSON(&users); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	var user models.User
	database.DB.Find(&user, "eamil = ?", user.Email)
	if user.ID == 0 {
		c.JSON(404, gin.H{"error": "invalide user /login credentialas"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(users.Password)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//create the access tokem

	accessToken, err := utils.CreateJWT(user.ID, 15*time.Minute)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "Could not create the access token",
		})
		return
	}
	// creating the refresh token longlived jwt
	refreshToken, err := utils.CreateRefreshJWT(user.ID, 7*24*time.Hour)
	if err != nil {
		c.JSON(500, gin.H{
			"error": "could not create the refresh token",
		})
		return
	}
	c.SetCookie("refresh_token", refreshToken, int((7 * 24 * time.Hour).Seconds()), "/", "localhost", false, true)
	c.JSON(200, gin.H{
		"access token": accessToken,
	})
}
func Logout(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(400, gin.H{
			"error": "unauthorised refrsh token has been given by the cookies",
		})
		return
	}

	// delete token from the DB
	database.DB.Where("token = ?", refreshToken).Delete(&models.RefreshToken{})

	//remove the cookies
	c.SetCookie("refresh_token", "", -1, "/", "localhost", false, true)
	c.JSON(200, gin.H{
		"message": "logout has been successfully",
	})

}

func Validate(c *gin.Context) {

	c.JSON(200, gin.H{
		"message": "i am logged in",
	})

}
