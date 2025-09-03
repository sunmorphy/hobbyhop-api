# HobbyHop API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication
Most endpoints require JWT authentication. Include the token in the Authorization header:
```
Authorization: Bearer <your_jwt_token>
```

---

## Authentication Endpoints

### Register User
**POST** `/auth/register`

Creates a new user account. Each device can only register one account.

**Request Body:**
```json
{
  "username": "johndoe",
  "display_name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "device_id": "android_abc123def456",
  "city": "Jakarta" // optional
}
```

**Device ID Requirements:**
- Must be unique per device
- Minimum 10 characters
- Use device-specific identifiers (Android ID, iOS identifierForVendor, etc.)
- Format: `platform_identifier` (e.g., `android_abc123def456`, `ios_12345678-1234-1234-1234-123456789012`)

**Response:**
```json
{
  "message": "User registered successfully",
  "user_id": 1
}
```

**Status Codes:**
- `201` Created - User registered successfully
- `400` Bad Request - Validation error
- `409` Conflict - Username, email, or device already has an account

**Possible 409 Error Messages:**
- `"This device already has an account registered. Only one account per device is allowed."`
- `"Username already exists"`
- `"Email already exists"`

---

### Login User
**POST** `/auth/login`

Authenticates user and returns JWT token. Handles device migration for existing users.

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123",
  "device_id": "android_abc123def456"
}
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "johndoe",
    "display_name": "John Doe",
    "email": "john@example.com",
    "profile_photo_url": null,
    "bio": null,
    "city": "Jakarta",
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

**Status Codes:**
- `200` OK - Login successful
- `401` Unauthorized - Invalid credentials
- `409` Conflict - Device is already registered with another account

**Device Handling:**
- If user has no device ID stored: device ID will be set on first login
- If user changes device: device ID will be updated (device migration)
- If device is already used by another user: login will be rejected

---

## User Endpoints

### Get User Profile
**GET** `/users/{id}`

Retrieves user profile information.

**Response:**
```json
{
  "id": 1,
  "username": "johndoe",
  "display_name": "John Doe",
  "email": "john@example.com",
  "profile_photo_url": "https://ik.imagekit.io/hobbyhop/profile.jpg",
  "bio": "Love outdoor activities!",
  "city": "Jakarta",
  "created_at": "2024-01-01T00:00:00Z"
}
```

**Status Codes:**
- `200` OK - User found
- `404` Not Found - User not found

---

### Update User Profile
**PUT** `/users/{id}`

Updates user profile information.

**Request Body (all fields optional):**
```json
{
  "display_name": "John Smith",
  "bio": "Updated bio",
  "city": "Bandung",
  "profile_photo_url": "https://ik.imagekit.io/hobbyhop/new-profile.jpg",
  "fcm_token": "firebase_token_here"
}
```

**Response:**
```json
{
  "message": "Profile updated successfully"
}
```

**Status Codes:**
- `200` OK - Profile updated
- `400` Bad Request - No fields to update or validation error
- `404` Not Found - User not found

---

### Get User Interests
**GET** `/users/{user_id}/interests`

Retrieves user's hobby interests.

**Response:**
```json
[
  {
    "id": 1,
    "name": "Photography",
    "category": "Creative",
    "image_url": "https://ik.imagekit.io/hobbyhop/photography.jpg"
  },
  {
    "id": 2,
    "name": "Hiking",
    "category": "Outdoor",
    "image_url": "https://ik.imagekit.io/hobbyhop/hiking.jpg"
  }
]
```

**Status Codes:**
- `200` OK - Interests retrieved

---

### Add User Interest
**POST** `/users/{user_id}/interests`

Adds a hobby to user's interests.

**Request Body:**
```json
{
  "hobby_id": 3
}
```

**Response:**
```json
{
  "message": "Interest added successfully"
}
```

**Status Codes:**
- `201` Created - Interest added
- `409` Conflict - Interest already exists

---

### Remove User Interest
**DELETE** `/users/{user_id}/interests/{hobby_id}`

Removes a hobby from user's interests.

**Response:**
```json
{
  "message": "Interest removed successfully"
}
```

**Status Codes:**
- `200` OK - Interest removed
- `404` Not Found - Interest not found

---

## Hobby Endpoints

### Get Hobbies
**GET** `/hobbies`

Retrieves all available hobbies.

**Query Parameters:**
- `category` (optional) - Filter by category

**Example:** `GET /hobbies?category=Outdoor`

**Response:**
```json
[
  {
    "id": 1,
    "name": "Photography",
    "category": "Creative",
    "image_url": "https://ik.imagekit.io/hobbyhop/photography.jpg"
  },
  {
    "id": 2,
    "name": "Hiking",
    "category": "Outdoor",
    "image_url": "https://ik.imagekit.io/hobbyhop/hiking.jpg"
  }
]
```

**Status Codes:**
- `200` OK - Hobbies retrieved

---

### Create Hobby
**POST** `/hobbies`

Creates a new hobby (Admin only).

**Request Body:**
```json
{
  "name": "Rock Climbing",
  "category": "Outdoor",
  "image_url": "https://ik.imagekit.io/hobbyhop/climbing.jpg"
}
```

**Response:**
```json
{
  "id": 5,
  "name": "Rock Climbing",
  "category": "Outdoor",
  "image_url": "https://ik.imagekit.io/hobbyhop/climbing.jpg"
}
```

**Status Codes:**
- `201` Created - Hobby created
- `400` Bad Request - Validation error

---

## Event Endpoints

### Get Events
**GET** `/events`

Retrieves public events with filtering options.

**Query Parameters:**
- `city` (optional) - Filter by city
- `hobby_id` (optional) - Filter by hobby
- `limit` (optional, default: 20) - Number of events to return
- `offset` (optional, default: 0) - Number of events to skip

**Example:** `GET /events?city=Jakarta&hobby_id=1&limit=10`

**Response:**
```json
[
  {
    "event": {
      "id": 1,
      "title": "Weekend Photography Walk",
      "description": "Explore Jakarta's hidden gems",
      "start_time": "2024-01-15T09:00:00Z",
      "end_time": "2024-01-15T12:00:00Z",
      "location_name": "Monas Park",
      "latitude": -6.1751,
      "longitude": 106.8451,
      "city": "Jakarta",
      "max_attendees": 15,
      "is_private": false,
      "created_at": "2024-01-01T00:00:00Z",
      "hobby_id": 1,
      "organizer_id": 2
    },
    "hobby_name": "Photography",
    "organizer_username": "jane_photographer",
    "attendee_count": 8
  }
]
```

**Status Codes:**
- `200` OK - Events retrieved

---

### Create Event
**POST** `/events`

Creates a new event.

**Request Body:**
```json
{
  "title": "Morning Hike at Mount Salak",
  "description": "Join us for a refreshing morning hike!",
  "start_time": "2024-01-20T06:00:00Z",
  "end_time": "2024-01-20T10:00:00Z",
  "location_name": "Mount Salak Trailhead",
  "latitude": -6.7203,
  "longitude": 106.7308,
  "city": "Bogor",
  "max_attendees": 20,
  "is_private": false,
  "hobby_id": 2,
  "organizer_id": 1
}
```

**Response:**
```json
{
  "id": 5,
  "title": "Morning Hike at Mount Salak",
  "description": "Join us for a refreshing morning hike!",
  "start_time": "2024-01-20T06:00:00Z",
  "end_time": "2024-01-20T10:00:00Z",
  "location_name": "Mount Salak Trailhead",
  "latitude": -6.7203,
  "longitude": 106.7308,
  "city": "Bogor",
  "max_attendees": 20,
  "is_private": false,
  "created_at": "2024-01-01T12:00:00Z",
  "hobby_id": 2,
  "organizer_id": 1
}
```

**Status Codes:**
- `201` Created - Event created
- `400` Bad Request - Validation error

---

### Get Event Details
**GET** `/events/{id}`

Retrieves detailed information about a specific event.

**Response:**
```json
{
  "event": {
    "id": 1,
    "title": "Weekend Photography Walk",
    "description": "Explore Jakarta's hidden gems",
    "start_time": "2024-01-15T09:00:00Z",
    "end_time": "2024-01-15T12:00:00Z",
    "location_name": "Monas Park",
    "latitude": -6.1751,
    "longitude": 106.8451,
    "city": "Jakarta",
    "max_attendees": 15,
    "is_private": false,
    "created_at": "2024-01-01T00:00:00Z",
    "hobby_id": 1,
    "organizer_id": 2,
    "hobby": {
      "id": 1,
      "name": "Photography",
      "category": "Creative",
      "image_url": "https://ik.imagekit.io/hobbyhop/photography.jpg"
    },
    "organizer": {
      "id": 2,
      "username": "jane_photographer",
      "display_name": "Jane Smith",
      "profile_photo_url": "https://ik.imagekit.io/hobbyhop/jane.jpg"
    }
  },
  "attendees": [
    {
      "user": {
        "id": 3,
        "username": "mike_photo",
        "display_name": "Mike Johnson",
        "profile_photo_url": "https://ik.imagekit.io/hobbyhop/mike.jpg"
      },
      "joined_at": "2024-01-02T10:00:00Z"
    }
  ]
}
```

**Status Codes:**
- `200` OK - Event found
- `404` Not Found - Event not found

---

### Join Event
**POST** `/events/{id}/join`

Join an event as an attendee.

**Request Body (form data):**
```
user_id: 3
```

**Response:**
```json
{
  "message": "Successfully joined event"
}
```

**Status Codes:**
- `200` OK - Successfully joined
- `409` Conflict - Already joined or event is full
- `400` Bad Request - User ID required

---

### Leave Event
**DELETE** `/events/{id}/leave`

Leave an event.

**Query Parameters:**
- `user_id` - ID of the user leaving the event

**Example:** `DELETE /events/1/leave?user_id=3`

**Response:**
```json
{
  "message": "Successfully left event"
}
```

**Status Codes:**
- `200` OK - Successfully left
- `404` Not Found - You are not attending this event

---

## Image Upload Endpoints

### Upload Image
**POST** `/upload/image`

Uploads an image to ImageKit.

**Request (multipart/form-data):**
```
image: [file]
```

**Response:**
```json
{
  "fileId": "unique_file_id",
  "name": "image.jpg",
  "url": "https://ik.imagekit.io/hobbyhop/image.jpg",
  "filePath": "/hobbyhop/image.jpg",
  "size": 1024000,
  "fileType": "image",
  "height": 800,
  "width": 600
}
```

**Status Codes:**
- `200` OK - Image uploaded successfully
- `400` Bad Request - No image file provided
- `500` Internal Server Error - ImageKit configuration missing or upload failed

---

### Get ImageKit Auth Parameters
**GET** `/imagekit/auth`

Retrieves ImageKit authentication parameters for client-side uploads.

**Response:**
```json
{
  "publicKey": "public_key_here",
  "urlEndpoint": "https://ik.imagekit.io/your_imagekit_id"
}
```

**Status Codes:**
- `200` OK - Parameters retrieved
- `500` Internal Server Error - Configuration missing

---

## Dashboard Endpoint

### Get Dashboard
**GET** `/dashboard`

Retrieves personalized dashboard data for a user.

**Query Parameters:**
- `user_id` - ID of the user (temporary - should come from JWT)

**Example:** `GET /dashboard?user_id=1`

**Response:**
```json
{
  "user_interests": [
    {
      "id": 1,
      "name": "Photography",
      "category": "Creative",
      "image_url": "https://ik.imagekit.io/hobbyhop/photography.jpg"
    }
  ],
  "upcoming_events": [
    {
      "event": {
        "id": 1,
        "title": "Weekend Photography Walk",
        "description": "Explore Jakarta's hidden gems",
        "start_time": "2024-01-15T09:00:00Z",
        "end_time": "2024-01-15T12:00:00Z",
        "location_name": "Monas Park",
        "city": "Jakarta",
        "max_attendees": 15,
        "is_private": false,
        "hobby_id": 1,
        "organizer_id": 2
      },
      "hobby_name": "Photography",
      "organizer_username": "jane_photographer"
    }
  ]
}
```

**Status Codes:**
- `200` OK - Dashboard data retrieved
- `400` Bad Request - User ID required

---

## Health Check

### Health Check
**GET** `/health`

Checks if the API is running.

**Response:**
```json
{
  "status": "OK",
  "message": "API is healthy"
}
```

**Status Codes:**
- `200` OK - API is healthy

---

## Error Responses

All endpoints may return the following error format:

```json
{
  "error": "Error message describing what went wrong"
}
```

**Common Status Codes:**
- `400` Bad Request - Invalid request data
- `401` Unauthorized - Authentication required or invalid
- `403` Forbidden - Insufficient permissions
- `404` Not Found - Resource not found
- `409` Conflict - Resource already exists
- `500` Internal Server Error - Server error

---

## Rate Limiting

Currently no rate limiting is implemented. Consider implementing rate limiting in production.

---

## CORS

CORS is enabled for all origins in development. Configure appropriately for production.

---

## Device ID Implementation

### Mobile App Integration
The mobile app should generate and store a unique device identifier:

**Android:**
```java
String deviceId = "android_" + Settings.Secure.getString(getContentResolver(), Settings.Secure.ANDROID_ID);
```

**iOS (Swift):**
```swift
let deviceId = "ios_" + (UIDevice.current.identifierForVendor?.uuidString ?? "unknown")
```

**React Native:**
```javascript
import DeviceInfo from 'react-native-device-info';
const deviceId = Platform.OS + '_' + DeviceInfo.getUniqueId();
```

### Security Considerations
- Device ID is never returned in API responses
- One account per device policy prevents account sharing
- Device migration is supported for users changing devices
- Existing users without device ID can set it on first login

---

## Notes

1. All timestamps are in UTC format (ISO 8601)
2. JWT token implementation is marked as TODO and needs to be completed
3. User ID extraction from JWT is currently using query parameters/form data temporarily
4. Admin authentication for hobby creation is not yet implemented
5. The API uses PostgreSQL as the database
6. Images are hosted on ImageKit.io
7. **Device ID is required for all authentication operations**
8. Each device can only have one account registered