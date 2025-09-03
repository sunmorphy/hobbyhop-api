package handlers

import (
	"context"
	"fmt"
	"hobbyhop-api/database"
	"hobbyhop-api/models"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if username, email, or device_id already exists
	var existingCount int
	err := database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE username = $1 OR email = $2 OR device_id = $3", req.Username, req.Email, req.DeviceID).Scan(&existingCount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if existingCount > 0 {
		// Check which field already exists for better error message
		var usernameCount, emailCount, deviceCount int
		database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE username = $1", req.Username).Scan(&usernameCount)
		database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE email = $1", req.Email).Scan(&emailCount)
		database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE device_id = $1", req.DeviceID).Scan(&deviceCount)
		
		if deviceCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "This device already has an account registered. Only one account per device is allowed."})
		} else if usernameCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		} else if emailCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Email already exists"})
		} else {
			c.JSON(http.StatusConflict, gin.H{"error": "Account with this information already exists"})
		}
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Insert user into database
	var userID uint
	query := `INSERT INTO users (username, display_name, email, password_hash, device_id, city, created_at) 
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	
	city := (*string)(nil)
	if req.City != "" {
		city = &req.City
	}

	err = database.DB.QueryRow(context.Background(), query, 
		req.Username, req.DisplayName, req.Email, string(hashedPassword), req.DeviceID, city, time.Now()).Scan(&userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user_id": userID,
	})
}

func LoginUser(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get user from database
	var user models.User
	query := `SELECT id, username, display_name, email, password_hash, device_id, profile_photo_url, bio, city, created_at 
			 FROM users WHERE email = $1`
	
	err := database.DB.QueryRow(context.Background(), query, req.Email).Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Email, &user.PasswordHash, &user.DeviceID,
		&user.ProfilePhotoURL, &user.Bio, &user.City, &user.CreatedAt,
	)
	
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Check device ID validation
	if user.DeviceID != "" && user.DeviceID != req.DeviceID {
		// Check if the new device ID is already used by another user
		var deviceCount int
		database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE device_id = $1 AND id != $2", req.DeviceID, user.ID).Scan(&deviceCount)
		if deviceCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "This device is already registered with another account"})
			return
		}
		
		// Update user's device ID (device migration)
		_, err = database.DB.Exec(context.Background(), "UPDATE users SET device_id = $1 WHERE id = $2", req.DeviceID, user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update device information"})
			return
		}
		user.DeviceID = req.DeviceID
	} else if user.DeviceID == "" {
		// For existing users who don't have device_id set yet
		var deviceCount int
		database.DB.QueryRow(context.Background(), "SELECT COUNT(*) FROM users WHERE device_id = $1", req.DeviceID).Scan(&deviceCount)
		if deviceCount > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "This device is already registered with another account"})
			return
		}
		
		// Set device ID for first time
		_, err = database.DB.Exec(context.Background(), "UPDATE users SET device_id = $1 WHERE id = $2", req.DeviceID, user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update device information"})
			return
		}
		user.DeviceID = req.DeviceID
	}

	// TODO: Generate JWT token
	token := "temp_jwt_token" // Replace with actual JWT generation

	c.JSON(http.StatusOK, models.LoginResponse{
		Token: token,
		User:  user,
	})
}

func GetUserProfile(c *gin.Context) {
	// TODO: Get user ID from JWT token
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	var user models.User
	query := `SELECT id, username, display_name, email, profile_photo_url, bio, city, created_at 
			 FROM users WHERE id = $1`
	
	err := database.DB.QueryRow(context.Background(), query, userID).Scan(
		&user.ID, &user.Username, &user.DisplayName, &user.Email,
		&user.ProfilePhotoURL, &user.Bio, &user.City, &user.CreatedAt,
	)
	
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func UpdateUserProfile(c *gin.Context) {
	var updateData struct {
		DisplayName     *string `json:"display_name"`
		Bio             *string `json:"bio"`
		City            *string `json:"city"`
		ProfilePhotoURL *string `json:"profile_photo_url"`
		FCMToken        *string `json:"fcm_token"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Get user ID from JWT token
	userID := c.Param("id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	// Build dynamic update query
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if updateData.DisplayName != nil {
		setClauses = append(setClauses, fmt.Sprintf("display_name = $%d", argIndex))
		args = append(args, *updateData.DisplayName)
		argIndex++
	}
	if updateData.Bio != nil {
		setClauses = append(setClauses, fmt.Sprintf("bio = $%d", argIndex))
		args = append(args, *updateData.Bio)
		argIndex++
	}
	if updateData.City != nil {
		setClauses = append(setClauses, fmt.Sprintf("city = $%d", argIndex))
		args = append(args, *updateData.City)
		argIndex++
	}
	if updateData.ProfilePhotoURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("profile_photo_url = $%d", argIndex))
		args = append(args, *updateData.ProfilePhotoURL)
		argIndex++
	}
	if updateData.FCMToken != nil {
		setClauses = append(setClauses, fmt.Sprintf("fcm_token = $%d", argIndex))
		args = append(args, *updateData.FCMToken)
		argIndex++
	}

	if len(setClauses) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}

	query := fmt.Sprintf("UPDATE users SET %s WHERE id = $%d", strings.Join(setClauses, ", "), argIndex)
	args = append(args, userID)

	_, err := database.DB.Exec(context.Background(), query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
	})
}

func GetDashboard(c *gin.Context) {
	// TODO: Get user ID from JWT token
	userID := c.Query("user_id") // Temporary - should come from JWT
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	// Get user's interests
	interestsQuery := `
		SELECT h.id, h.name, h.category, h.image_url
		FROM hobbies h
		JOIN user_interests ui ON h.id = ui.hobby_id
		WHERE ui.user_id = $1
	`

	rows, err := database.DB.Query(context.Background(), interestsQuery, userID)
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
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan hobby data"})
			return
		}
		hobbies = append(hobbies, hobby)
	}

	// Get upcoming events for user's city
	eventsQuery := `
		SELECT e.id, e.title, e.description, e.start_time, e.end_time, 
			   e.location_name, e.latitude, e.longitude, e.city, e.max_attendees,
			   e.is_private, e.created_at, e.hobby_id, e.organizer_id,
			   h.name as hobby_name, u.username as organizer_username
		FROM events e
		JOIN hobbies h ON e.hobby_id = h.id
		JOIN users u ON e.organizer_id = u.id
		WHERE e.start_time > NOW() AND e.is_private = false
		ORDER BY e.start_time ASC
		LIMIT 10
	`

	eventRows, err := database.DB.Query(context.Background(), eventsQuery)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}
	defer eventRows.Close()

	var events []map[string]interface{}
	for eventRows.Next() {
		var event models.Event
		var hobbyName, organizerUsername string
		
		err := eventRows.Scan(
			&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime,
			&event.LocationName, &event.Latitude, &event.Longitude, &event.City,
			&event.MaxAttendees, &event.IsPrivate, &event.CreatedAt,
			&event.HobbyID, &event.OrganizerID, &hobbyName, &organizerUsername,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan event data"})
			return
		}
		
		eventData := map[string]interface{}{
			"event":              event,
			"hobby_name":        hobbyName,
			"organizer_username": organizerUsername,
		}
		events = append(events, eventData)
	}

	c.JSON(http.StatusOK, gin.H{
		"user_interests": hobbies,
		"upcoming_events": events,
	})
}