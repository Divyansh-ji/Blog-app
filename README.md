# Blog API

A RESTful Blog API built with Go, Gin framework, and PostgreSQL. This API provides endpoints for user authentication, blog post management, and commenting system.

## Features

- **User Authentication**: Sign up, login, and logout with JWT tokens
- **Blog Posts**: Create, read, update, and delete blog posts
- **Comments**: Add comments to posts and retrieve comments by post
- **User Management**: Get user profile and manage user data
- **Security**: JWT-based authentication with middleware protection

## Tech Stack

- **Backend**: Go 1.24.5
- **Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Authentication**: JWT (JSON Web Tokens)
- **Environment**: godotenv for configuration

## Prerequisites

- Go 1.24.5 or higher
- PostgreSQL database
- Git

## Installation & Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd Blog-Api
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```
   Edit the `.env` file with your configuration:
   ```
   DB_url=postgres://username:password@localhost:5432/blog_db
   SECRET=your-super-secret-jwt-key-here
   PORT=8080
   ```

4. **Set up PostgreSQL database**
   - Create a PostgreSQL database named `blog_db`
   - Update the `DB_url` in your `.env` file with your database credentials

5. **Run the application**
   ```bash
   go run cmd/main.go
   ```

   The server will start on `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /api/v1/auth/signup` - Register a new user
- `POST /api/v1/auth/login` - Login user
- `POST /api/v1/auth/logout` - Logout user

### Posts (Protected)
- `POST /api/v1/posts` - Create a new post
- `GET /api/v1/posts` - Get all posts
- `GET /api/v1/users/:id/posts` - Get posts by user
- `PUT /api/v1/posts/:id` - Update a post
- `DELETE /api/v1/posts/:id` - Delete a post

### Comments (Protected)
- `POST /api/v1/posts/:id/comments` - Add comment to a post
- `GET /api/v1/posts/:id/comments` - Get comments for a post

### Users (Protected)
- `GET /api/v1/users/me` - Get current user profile

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## Example Usage

### 1. Register a new user
```bash
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "password123"
  }'
```

### 3. Create a post (with JWT token)
```bash
curl -X POST http://localhost:8080/api/v1/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "title": "My First Post",
    "content": "This is the content of my first blog post."
  }'
```

### 4. Get all posts
```bash
curl -X GET http://localhost:8080/api/v1/posts \
  -H "Authorization: Bearer <your-jwt-token>"
```

## Project Structure

```
Blog-Api/
├── cmd/
│   └── main.go                 # Application entry point
├── internals/
│   ├── config/
│   │   └── config.go          # Configuration management
│   ├── database/
│   │   ├── db.go              # Database connection
│   │   ├── LoadEnvVar.go      # Environment variable loading
│   │   └── SyncDatabase.go    # Database migrations
│   ├── handlers/
│   │   ├── auth_handler.go    # Authentication handlers
│   │   ├── post_handlers.go   # Post-related handlers
│   │   ├── comment_handlers.go # Comment handlers
│   │   └── user_handler.go    # User handlers
│   ├── middleware/
│   │   └── auth_middleware.go # JWT authentication middleware
│   ├── models/
│   │   ├── user.go            # User model
│   │   ├── post.go            # Post model
│   │   ├── comment.go         # Comment model
│   │   └── refresh.go         # Refresh token model
│   ├── routes/
│   │   └── routes.go          # Route definitions
│   └── utils/
│       ├── jwt.go             # JWT utility functions
│       └── hash.go            # Password hashing utilities
├── go.mod                     # Go module file
├── go.sum                     # Go module checksums
└── README.md                  # This file
```

## Database Schema

### Users Table
- `id` (Primary Key)
- `name`
- `email` (Unique)
- `password` (Hashed)
- `created_at`
- `updated_at`

### Posts Table
- `id` (Primary Key)
- `title`
- `content`
- `author_id` (Foreign Key to Users)
- `created_at`
- `updated_at`

### Comments Table
- `id` (Primary Key)
- `body`
- `post_id` (Foreign Key to Posts)
- `author_id` (Foreign Key to Users)
- `created_at`
- `updated_at`

## Development

### Running in Development Mode
```bash
go run cmd/main.go
```

### Building for Production
```bash
go build -o blog-api cmd/main.go
./blog-api
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

If you have any questions or issues, please open an issue on GitHub.
