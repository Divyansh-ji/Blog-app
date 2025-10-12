package handlers

import (
	"net/http"
	"strconv"

	"github.com/Divyansh-ji/Blog-app/internals/database"
	"github.com/Divyansh-ji/Blog-app/internals/models"
	"github.com/gin-gonic/gin"
)

func Createpost(c *gin.Context) {
	var post models.Post

	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "error has",
		})
		return
	}
	post.AuthorID = c.MustGet("UserID").(uint)
	if err := database.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "internal server error",
		})
		return
	}

}
func ReadPost(c *gin.Context) {
	var post []models.Post

	if err := database.DB.Find(&post).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "error has been occured",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{"post": post})
}
func Getpostbyuser(c *gin.Context) {
	UserId := c.Param("id")

	var posts []models.Post // more than one post can exist for the user

	if err := database.DB.Where("author_id", UserId).Preload("Author").Find(&posts).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "bad request has been occured",
		})
		return
	}
	if len(posts) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No posts found for this user"})
		return
	}

	// 5️⃣ Return the posts
	c.JSON(http.StatusOK, gin.H{
		"count": len(posts),
		"posts": posts,
	})

}
func DeletePost(c *gin.Context) {
	id := c.Param("id")
	idint, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid note ID"})
		return

	}
	var post models.Post
	if err := database.DB.First(&post, idint).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Note not found"})
		return
	}
	database.DB.Delete(&post)
	c.JSON(http.StatusOK, gin.H{"post": post})

}
