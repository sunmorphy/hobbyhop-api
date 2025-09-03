# HobbyHop API

A Go backend API for the HobbyHop mobile application using PostgreSQL Neon database.

## Features

- RESTful API built with Gin framework
- PostgreSQL database connection without ORM (using pgx driver)
- Environment-based configuration
- CORS support for mobile apps
- Basic user authentication endpoints
- Health check endpoint

## Project Structure

```
hobbyhop-api/
├── database/           # Database connection
├── handlers/           # HTTP request handlers
├── models/            # Data models
├── routes/            # Route definitions
├── main.go           # Application entry point
├── go.mod            # Go module dependencies
├── .env.example      # Environment variables template
└── README.md         # This file
```

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and update with your Neon database URL
3. Install dependencies:
   ```bash
   go mod tidy
   ```
4. Run the application:
   ```bash
   go run main.go
   ```

## Environment Variables

- `PORT`: Server port (default: 8080)
- `DATABASE_URL`: PostgreSQL Neon database connection string
- `JWT_SECRET`: Secret key for JWT tokens
- `GIN_MODE`: Gin framework mode (debug/release)

## API Endpoints

### Health
- `GET /api/v1/health` - Health check

### Users
- `POST /api/v1/users/register` - Register new user
- `POST /api/v1/users/login` - User login
- `GET /api/v1/users/profile` - Get user profile
- `PUT /api/v1/users/profile` - Update user profile

### Protected Routes
- `GET /api/v1/dashboard` - Get dashboard data (requires auth)

## Database Setup

Create the following table in your Neon PostgreSQL database:

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    name VARCHAR(255),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## TODO

- [ ] Implement password hashing
- [ ] Add JWT authentication middleware
- [ ] Complete user registration and login logic
- [ ] Add input validation
- [ ] Implement proper error handling
- [ ] Add database migrations
- [ ] Add unit tests