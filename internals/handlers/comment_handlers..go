package handlers

import (
	"fmt"
	"net/http"

	"github.com/Divyansh-ji/Blog-app/internals/database"
	"github.com/Divyansh-ji/Blog-app/internals/models"
	"github.com/gin-gonic/gin"
)

type CommentInput struct {
	Body string `json:"body" binding:"required"`
}

func AddCommentToPost(c *gin.Context) {
	// 1️⃣ Get post ID from URL
	postID := c.Param("id")

	// 2️⃣ Bind input
	var input CommentInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3️⃣ Get user ID from JWT (assuming AuthMiddleware sets "userID")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// 4️⃣ Create comment object
	comment := models.Comment{
		Body:     input.Body,
		PostID:   parseUint(postID),
		AuthorID: userID.(uint),
	}

	// 5️⃣ Save to DB
	if err := database.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add comment"})
		return
	}

	// 6️⃣ Return success
	c.JSON(http.StatusOK, gin.H{
		"message": "Comment added successfully",
		"comment": comment,
	})
}

// Helper to convert string to uint
func parseUint(s string) uint {
	var id uint
	fmt.Sscanf(s, "%d", &id)
	return id
}
func GetCommentsByPost(c *gin.Context) {
	postID := c.Param("id")
	var comments []models.Comment

	if err := database.DB.Where("post_id = ?", postID).
		Preload("Author").
		Order("created_at desc").
		Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load comments"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(comments), "comments": comments})
}
