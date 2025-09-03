package models

import "time"

type User struct {
	ID               uint      `json:"id" db:"id"`
	Username         string    `json:"username" db:"username"`
	DisplayName      string    `json:"display_name" db:"display_name"`
	Email            string    `json:"email" db:"email"`
	PasswordHash     string    `json:"-" db:"password_hash"`
	DeviceID         string    `json:"-" db:"device_id"`
	ProfilePhotoURL  *string   `json:"profile_photo_url" db:"profile_photo_url"`
	Bio              *string   `json:"bio" db:"bio"`
	City             *string   `json:"city" db:"city"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	FCMToken         *string   `json:"fcm_token,omitempty" db:"fcm_token"`
}

type Hobby struct {
	ID       uint    `json:"id" db:"id"`
	Name     string  `json:"name" db:"name"`
	Category *string `json:"category" db:"category"`
	ImageURL *string `json:"image_url" db:"image_url"`
}

type Event struct {
	ID           uint      `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Description  *string   `json:"description" db:"description"`
	StartTime    time.Time `json:"start_time" db:"start_time"`
	EndTime      *time.Time `json:"end_time" db:"end_time"`
	LocationName *string   `json:"location_name" db:"location_name"`
	Latitude     *float64  `json:"latitude" db:"latitude"`
	Longitude    *float64  `json:"longitude" db:"longitude"`
	City         string    `json:"city" db:"city"`
	MaxAttendees uint      `json:"max_attendees" db:"max_attendees"`
	IsPrivate    bool      `json:"is_private" db:"is_private"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	HobbyID      uint      `json:"hobby_id" db:"hobby_id"`
	OrganizerID  uint      `json:"organizer_id" db:"organizer_id"`
	
	// Related data (populated via joins)
	Hobby     *Hobby `json:"hobby,omitempty"`
	Organizer *User  `json:"organizer,omitempty"`
}

type EventAttendee struct {
	UserID   uint      `json:"user_id" db:"user_id"`
	EventID  uint      `json:"event_id" db:"event_id"`
	JoinedAt time.Time `json:"joined_at" db:"joined_at"`
	
	// Related data
	User  *User  `json:"user,omitempty"`
	Event *Event `json:"event,omitempty"`
}

type UserInterest struct {
	UserID  uint `json:"user_id" db:"user_id"`
	HobbyID uint `json:"hobby_id" db:"hobby_id"`
	
	// Related data
	User  *User  `json:"user,omitempty"`
	Hobby *Hobby `json:"hobby,omitempty"`
}

type EventComment struct {
	ID        uint      `json:"id" db:"id"`
	Text      string    `json:"text" db:"text"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	EventID   uint      `json:"event_id" db:"event_id"`
	UserID    uint      `json:"user_id" db:"user_id"`
	
	// Related data
	User  *User  `json:"user,omitempty"`
	Event *Event `json:"event,omitempty"`
}

// Request/Response DTOs
type RegisterRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=50"`
	DisplayName string `json:"display_name" binding:"required,max=100"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	DeviceID    string `json:"device_id" binding:"required,min=10"`
	City        string `json:"city,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	DeviceID string `json:"device_id" binding:"required,min=10"`
}

type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}