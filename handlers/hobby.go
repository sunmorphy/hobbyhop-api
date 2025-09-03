package handlers

import (
	"context"
	"hobbyhop-api/database"
	"hobbyhop-api/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetHobbies(c *gin.Context) {
	category := c.Query("category")
	
	var query string
	var args []interface{}
	
	if category != "" {
		query = "SELECT id, name, category, image_url FROM hobbies WHERE category = $1 ORDER BY name"
		args = append(args, category)
	} else {
		query = "SELECT id, name, category, image_url FROM hobbies ORDER BY name"
	}

	rows, err := database.DB.Query(context.Background(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch hobbies"})
		return
	}
	defer rows.Close()

	var hobbies []models.Hobby
	for rows.Next() {
		var hobby models.Hobby
		err := rows.Scan(&hobby.ID, &hobby.Name, &hobby.Category, &hobby.ImageURL)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan hobby data"})
			return
		}
		hobbies = append(hobbies, hobby)
	}

	c.JSON(http.StatusOK, hobbies)
}

func CreateHobby(c *gin.Context) {
	var hobby models.Hobby
	if err := c.ShouldBindJSON(&hobby); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := "INSERT INTO hobbies (name, category, image_url) VALUES ($1, $2, $3) RETURNING id"
	err := database.DB.QueryRow(context.Background(), query, hobby.Name, hobby.Category, hobby.ImageURL).Scan(&hobby.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create hobby"})
		return
	}

	c.JSON(http.StatusCreated, hobby)
}

func GetUserInterests(c *gin.Context) {
	userID := c.Param("user_id")

	query := `
		SELECT h.id, h.name, h.category, h.image_url
		FROM hobbies h
		JOIN user_interests ui ON h.id = ui.hobby_id
		WHERE ui.user_id = $1
		ORDER BY h.name
	`

	rows, err := database.DB.Query(context.Background(), query, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user interests"})
		return
	}
	defer rows.Close()

	var hobbies []models.Hobby
	for rows.Next() {
		var hobby models.Hobby
		err := rows.Scan(&hobby.ID, &hobby.Name, &hobby.Category, &hobby.ImageURL)
		if err != nil {
			continue
		}
		hobbies = append(hobbies, hobby)
	}

	c.JSON(http.StatusOK, hobbies)
}

func AddUserInterest(c *gin.Context) {
	userID := c.Param("user_id")
	var request struct {
		HobbyID uint `json:"hobby_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if interest already exists
	var count int
	err := database.DB.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM user_interests WHERE user_id = $1 AND hobby_id = $2",
		userID, request.HobbyID).Scan(&count)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Interest already exists"})
		return
	}

	// Add interest
	_, err = database.DB.Exec(context.Background(),
		"INSERT INTO user_interests (user_id, hobby_id) VALUES ($1, $2)",
		userID, request.HobbyID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add interest"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Interest added successfully"})
}

func RemoveUserInterest(c *gin.Context) {
	userID := c.Param("user_id")
	hobbyID := c.Param("hobby_id")

	result, err := database.DB.Exec(context.Background(),
		"DELETE FROM user_interests WHERE user_id = $1 AND hobby_id = $2",
		userID, hobbyID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove interest"})
		return
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Interest not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Interest removed successfully"})
}