package handlers

import (
	"context"
	"fmt"
	"hobbyhop-api/database"
	"hobbyhop-api/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateEvent(c *gin.Context) {
	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// TODO: Get organizer ID from JWT token
	if event.OrganizerID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Organizer ID is required"})
		return
	}

	// Insert event into database
	query := `INSERT INTO events (title, description, start_time, end_time, location_name, 
			 latitude, longitude, city, max_attendees, is_private, hobby_id, organizer_id, created_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`

	err := database.DB.QueryRow(context.Background(), query,
		event.Title, event.Description, event.StartTime, event.EndTime,
		event.LocationName, event.Latitude, event.Longitude, event.City,
		event.MaxAttendees, event.IsPrivate, event.HobbyID, event.OrganizerID,
		time.Now()).Scan(&event.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		return
	}

	c.JSON(http.StatusCreated, event)
}

func GetEvents(c *gin.Context) {
	city := c.Query("city")
	hobbyID := c.Query("hobby_id")
	limit := c.DefaultQuery("limit", "20")
	offset := c.DefaultQuery("offset", "0")

	// Build query with filters
	baseQuery := `
		SELECT e.id, e.title, e.description, e.start_time, e.end_time,
			   e.location_name, e.latitude, e.longitude, e.city, e.max_attendees,
			   e.is_private, e.created_at, e.hobby_id, e.organizer_id,
			   h.name as hobby_name, u.username as organizer_username,
			   COUNT(ea.user_id) as attendee_count
		FROM events e
		JOIN hobbies h ON e.hobby_id = h.id
		JOIN users u ON e.organizer_id = u.id
		LEFT JOIN event_attendees ea ON e.id = ea.event_id
		WHERE e.start_time > NOW() AND e.is_private = false
	`

	args := []interface{}{}
	argIndex := 1

	if city != "" {
		baseQuery += fmt.Sprintf(" AND e.city = $%d", argIndex)
		args = append(args, city)
		argIndex++
	}

	if hobbyID != "" {
		baseQuery += fmt.Sprintf(" AND e.hobby_id = $%d", argIndex)
		args = append(args, hobbyID)
		argIndex++
	}

	baseQuery += " GROUP BY e.id, h.name, u.username ORDER BY e.start_time ASC"
	baseQuery += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, limit, offset)

	rows, err := database.DB.Query(context.Background(), baseQuery, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}
	defer rows.Close()

	var events []map[string]interface{}
	for rows.Next() {
		var event models.Event
		var hobbyName, organizerUsername string
		var attendeeCount int

		err := rows.Scan(
			&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime,
			&event.LocationName, &event.Latitude, &event.Longitude, &event.City,
			&event.MaxAttendees, &event.IsPrivate, &event.CreatedAt,
			&event.HobbyID, &event.OrganizerID, &hobbyName, &organizerUsername, &attendeeCount,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan event data"})
			return
		}

		eventData := map[string]interface{}{
			"event":              event,
			"hobby_name":        hobbyName,
			"organizer_username": organizerUsername,
			"attendee_count":    attendeeCount,
		}
		events = append(events, eventData)
	}

	c.JSON(http.StatusOK, events)
}

func GetEvent(c *gin.Context) {
	eventID := c.Param("id")

	query := `
		SELECT e.id, e.title, e.description, e.start_time, e.end_time,
			   e.location_name, e.latitude, e.longitude, e.city, e.max_attendees,
			   e.is_private, e.created_at, e.hobby_id, e.organizer_id,
			   h.name as hobby_name, h.category, h.image_url,
			   u.username, u.display_name, u.profile_photo_url
		FROM events e
		JOIN hobbies h ON e.hobby_id = h.id
		JOIN users u ON e.organizer_id = u.id
		WHERE e.id = $1
	`

	var event models.Event
	var hobby models.Hobby
	var organizer models.User

	err := database.DB.QueryRow(context.Background(), query, eventID).Scan(
		&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime,
		&event.LocationName, &event.Latitude, &event.Longitude, &event.City,
		&event.MaxAttendees, &event.IsPrivate, &event.CreatedAt,
		&event.HobbyID, &event.OrganizerID,
		&hobby.Name, &hobby.Category, &hobby.ImageURL,
		&organizer.Username, &organizer.DisplayName, &organizer.ProfilePhotoURL,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	// Get attendees
	attendeesQuery := `
		SELECT u.id, u.username, u.display_name, u.profile_photo_url, ea.joined_at
		FROM event_attendees ea
		JOIN users u ON ea.user_id = u.id
		WHERE ea.event_id = $1
		ORDER BY ea.joined_at ASC
	`

	attendeeRows, err := database.DB.Query(context.Background(), attendeesQuery, eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch attendees"})
		return
	}
	defer attendeeRows.Close()

	var attendees []map[string]interface{}
	for attendeeRows.Next() {
		var attendee models.User
		var joinedAt time.Time

		err := attendeeRows.Scan(&attendee.ID, &attendee.Username, &attendee.DisplayName,
			&attendee.ProfilePhotoURL, &joinedAt)
		if err != nil {
			continue
		}

		attendeeData := map[string]interface{}{
			"user":      attendee,
			"joined_at": joinedAt,
		}
		attendees = append(attendees, attendeeData)
	}

	event.Hobby = &hobby
	event.Organizer = &organizer

	c.JSON(http.StatusOK, map[string]interface{}{
		"event":     event,
		"attendees": attendees,
	})
}

func JoinEvent(c *gin.Context) {
	eventID := c.Param("id")
	// TODO: Get user ID from JWT token
	userID := c.PostForm("user_id") // Temporary

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	// Check if already joined
	var count int
	err := database.DB.QueryRow(context.Background(),
		"SELECT COUNT(*) FROM event_attendees WHERE event_id = $1 AND user_id = $2",
		eventID, userID).Scan(&count)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Already joined this event"})
		return
	}

	// Check event capacity
	var maxAttendees, currentAttendees int
	err = database.DB.QueryRow(context.Background(),
		`SELECT e.max_attendees, COUNT(ea.user_id) 
		 FROM events e 
		 LEFT JOIN event_attendees ea ON e.id = ea.event_id 
		 WHERE e.id = $1 GROUP BY e.max_attendees`,
		eventID).Scan(&maxAttendees, &currentAttendees)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check event capacity"})
		return
	}

	if maxAttendees > 0 && currentAttendees >= maxAttendees {
		c.JSON(http.StatusConflict, gin.H{"error": "Event is full"})
		return
	}

	// Join event
	_, err = database.DB.Exec(context.Background(),
		"INSERT INTO event_attendees (event_id, user_id, joined_at) VALUES ($1, $2, $3)",
		eventID, userID, time.Now())

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to join event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully joined event"})
}

func LeaveEvent(c *gin.Context) {
	eventID := c.Param("id")
	// TODO: Get user ID from JWT token
	userID := c.Query("user_id") // Temporary

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
		return
	}

	result, err := database.DB.Exec(context.Background(),
		"DELETE FROM event_attendees WHERE event_id = $1 AND user_id = $2",
		eventID, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to leave event"})
		return
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "You are not attending this event"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully left event"})
}