# Mzansi News - Blog Platform

A full-featured blog platform built with Go, featuring user authentication, CRUD operations, categories, tags, and a comment system.

## Features

- **User Authentication**: JWT-based authentication with registration and login
- **Blog Management**: Create, read, update, and delete blog posts
- **Categories & Tags**: Organize content with categories and tags
- **Comment System**: Nested comments with approval system
- **Admin Dashboard**: Content management interface
- **Responsive Design**: Modern, mobile-friendly UI with Bootstrap
- **RESTful API**: Complete API for all operations

## Tech Stack

- **Backend**: Go with Gin framework
- **Database**: PostgreSQL
- **Frontend**: HTML templates with Bootstrap 5
- **Authentication**: JWT tokens
- **Styling**: Custom CSS with Bootstrap

## Project Structure

```
mzansi-news/
├── main.go                 # Application entry point
├── go.mod                  # Go module file
├── internal/               # Internal packages
│   ├── config/            # Configuration management
│   ├── database/          # Database connection and migrations
│   ├── handlers/          # HTTP handlers
│   ├── middleware/        # Custom middleware
│   ├── models/            # Data models
│   ├── routes/            # Route definitions
│   └── services/          # Business logic
├── templates/             # HTML templates
│   ├── admin/            # Admin templates
│   ├── auth/             # Authentication templates
│   └── *.html            # Main templates
├── static/               # Static assets
│   ├── css/             # Stylesheets
│   └── js/              # JavaScript files
└── README.md            # This file
```

## Prerequisites

- Go 1.21 or higher
- PostgreSQL 12 or higher
- Git

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd mzansi-news
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up PostgreSQL database**
   ```bash
   # Create database
   createdb mzansi_news
   
   # Or using psql
   psql -U postgres
   CREATE DATABASE mzansi_news;
   \q
   ```

4. **Configure environment variables**
   ```bash
   export DATABASE_URL="postgres://username:password@localhost/mzansi_news?sslmode=disable"
   export JWT_SECRET="your-secret-key-change-in-production"
   export PORT="8080"
   export ENVIRONMENT="development"
   ```

5. **Run the application**
   ```bash
   go run main.go
   ```

The application will be available at `http://localhost:8080`

## API Endpoints

### Authentication
- `POST /auth/register` - Register a new user
- `POST /auth/login` - Login user
- `GET /auth/profile` - Get user profile (requires auth)

### Posts
- `GET /posts` - Get all posts (with pagination)
- `GET /posts/:id` - Get single post
- `POST /api/posts` - Create post (requires auth)
- `PUT /api/posts/:id` - Update post (requires auth)
- `DELETE /api/posts/:id` - Delete post (requires auth)

### Categories
- `GET /categories` - Get all categories
- `POST /api/admin/categories` - Create category (admin only)
- `PUT /api/admin/categories/:id` - Update category (admin only)
- `DELETE /api/admin/categories/:id` - Delete category (admin only)

### Tags
- `GET /tags` - Get all tags
- `POST /api/admin/tags` - Create tag (admin only)
- `DELETE /api/admin/tags/:id` - Delete tag (admin only)

### Comments
- `GET /posts/:postId/comments` - Get comments for a post
- `POST /api/comments` - Create comment (requires auth)
- `PUT /api/comments/:id` - Update comment (requires auth)
- `DELETE /api/comments/:id` - Delete comment (requires auth)
- `POST /api/admin/comments/:id/approve` - Approve comment (admin only)

## Database Schema

The application uses the following main tables:

- **users**: User accounts and authentication
- **posts**: Blog posts with content and metadata
- **categories**: Post categories
- **tags**: Post tags
- **post_tags**: Many-to-many relationship between posts and tags
- **comments**: User comments on posts

## Configuration

The application can be configured using environment variables:

- `DATABASE_URL`: PostgreSQL connection string
- `JWT_SECRET`: Secret key for JWT token signing
- `PORT`: Server port (default: 8080)
- `ENVIRONMENT`: Environment mode (development/production)

## Development

### Running in Development Mode

```bash
# Set development environment
export ENVIRONMENT=development

# Run with hot reload (requires air)
air

# Or run directly
go run main.go
```

### Database Migrations

The application automatically runs database migrations on startup. The migration SQL is defined in `internal/database/database.go`.

### Adding New Features

1. Create models in `internal/models/`
2. Add service methods in `internal/services/`
3. Create handlers in `internal/handlers/`
4. Add routes in `internal/routes/routes.go`
5. Create templates in `templates/`

## Deployment

### Using Docker

1. Create a `Dockerfile`:
   ```dockerfile
   FROM golang:1.21-alpine AS builder
   WORKDIR /app
   COPY . .
   RUN go mod download
   RUN go build -o main .

   FROM alpine:latest
   RUN apk --no-cache add ca-certificates
   WORKDIR /root/
   COPY --from=builder /app/main .
   COPY --from=builder /app/templates ./templates
   COPY --from=builder /app/static ./static
   CMD ["./main"]
   ```

2. Build and run:
   ```bash
   docker build -t mzansi-news .
   docker run -p 8080:8080 -e DATABASE_URL="your-db-url" mzansi-news
   ```

### Using Systemd

1. Create a service file `/etc/systemd/system/mzansi-news.service`
2. Enable and start the service:
   ```bash
   sudo systemctl enable mzansi-news
   sudo systemctl start mzansi-news
   ```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions, please open an issue on GitHub.

## Roadmap

- [ ] Email notifications for comments
- [ ] Search functionality
- [ ] Image upload and management
- [ ] Social media integration
- [ ] Multi-language support
- [ ] Advanced admin analytics
- [ ] API rate limiting
- [ ] Caching layer
- [ ] Unit and integration tests
