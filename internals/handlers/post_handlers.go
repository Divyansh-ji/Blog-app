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
	post.AuthorID = c.MustGet("userID").(uint)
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
func GetAllPostsByUser(c *gin.Context) {
	// 1️⃣ Get the user ID from URL
	userID := c.Param("id")

	// 2️⃣ Define a slice to hold posts
	var posts []models.Post

	// 3️⃣ Fetch posts that belong to this user
	// Preload("Author") loads full author info from User table
	if err := database.DB.
		Where("author_id = ?", userID).
		Preload("Author").
		Order("created_at desc").
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

	// 4️⃣ If no posts found
	if len(posts) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": "No posts found for this user"})
		return
	}

	// 5️⃣ Return posts as JSON
	c.JSON(http.StatusOK, gin.H{
		"count": len(posts),
		"posts": posts,
	})
}

func UpdatePost(c *gin.Context) {
	id := c.Param("id")
	idint, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid post ID"})
		return
	}

	// Get the post
	var post models.Post
	if err := database.DB.First(&post, idint).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
		return
	}

	// Check if user is the author
	userID := c.MustGet("userID").(uint)
	if post.AuthorID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "You can only update your own posts"})
		return
	}

	// Parse update data
	var updateData struct {
		Title   string `json:"title"`
		Content string `json:"content"`
	}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update the post
	if updateData.Title != "" {
		post.Title = updateData.Title
	}
	if updateData.Content != "" {
		post.Content = updateData.Content
	}

	if err := database.DB.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update post"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Post updated successfully", "post": post})
}
