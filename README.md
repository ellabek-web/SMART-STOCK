# Smart Stock - Inventory & Sales Management System

A modern backend API for inventory and sales management with user authentication, JWT tokens, and email-based password recovery.

## Features

- ✅ User registration and authentication
- ✅ JWT-based authorization
- ✅ Secure password hashing with bcrypt
- ✅ Password reset via email
- ✅ PostgreSQL database with GORM ORM
- ✅ Swagger API documentation
- ✅ Clean layered architecture

## Tech Stack

- **Language**: Go 1.24.5
- **Framework**: Gorilla Mux
- **Database**: PostgreSQL + GORM
- **Authentication**: JWT
- **Email**: SMTP (Gmail)
- **API Docs**: Swagger/OpenAPI

## Project Structure

```
smart-stock-backend/
├── cmd/main.go                 # Application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── database/               # Database connection & migrations
│   ├── models/                 # Data models (User, PasswordResetToken)
│   ├── repositories/           # Data access layer
│   ├── services/               # Business logic (Auth, Email)
│   ├── handlers/               # HTTP request handlers
│   └── docs/                   # Swagger documentation
├── go.mod & go.sum            # Go dependencies
└── .env.example               # Environment variables template
```

## Prerequisites

- Go 1.24.5 or higher
- PostgreSQL 12+
- Gmail account with app password (for email functionality)

## Setup

### 1. Clone the repository

```bash
git clone https://github.com/yourusername/smart-stock.git
cd smart-stock/smart-stock-backend
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

```bash
cp .env.example .env
```

Edit `.env` with your configuration:
- PostgreSQL connection string
- JWT secret key
- Gmail SMTP credentials
- Application URL

### 4. Run the application

```bash
go run cmd/main.go
```

The server will start on `http://localhost:8080`

### 5. Access API Documentation

Open your browser and navigate to:
```
http://localhost:8080/swagger/index.html
```

## API Endpoints

All endpoints are prefixed with `/api`

### Authentication

- `POST /register` - Register a new user
- `POST /login` - Login and get JWT token
- `POST /forgot-password` - Request password reset email
- `POST /reset-password` - Reset password with token

## Example Requests

### Register
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepass123",
    "confirm_password": "securepass123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepass123"
  }'
```

### Forgot Password
```bash
curl -X POST http://localhost:8080/api/forgot-password \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com"
  }'
```

### Reset Password
```bash
curl -X POST http://localhost:8080/api/reset-password \
  -H "Content-Type: application/json" \
  -d '{
    "token": "reset_token_from_email",
    "new_password": "newpass123",
    "confirm_password": "newpass123"
  }'
```

## Environment Variables

See `.env.example` for all available configuration options.

## License

MIT License - see LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Support

For issues and questions, please open an issue on GitHub.
