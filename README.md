# Book Library Web Application

A simple web-based book library application built with Go and Gin framework. This application allows users to register, log in, and manage their book collection.

## Features

- User authentication (register, login, logout)
- Session management
- Responsive web interface
- Book management (add, view, update, delete)
- Clean and modern UI with Tailwind CSS

## Prerequisites

- Go 1.16 or higher
- Git

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/ahmed/booklibrary.git
   cd booklibrary
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Run the application:
   ```bash
   go run .
   ```

4. Open your browser and navigate to:
   - http://localhost:8080

## Project Structure

```
booklibrary/
├── auth/             # Session management
├── models/           # Data models (Book, User, AuthService)
├── static/           # Static files (CSS, JS, images)
├── storage/          # Data persistence
├── web/              # Web handlers and templates
└── main.go           # Application entry point
```

## API Endpoints

### Authentication
- `GET /login` - Show login form
- `POST /login` - Process login
- `GET /register` - Show registration form
- `POST /register` - Process registration
- `GET /logout` - Logout user

### Books
- `GET /` - List all books (requires authentication)
- `GET /books/add` - Show add book form (coming soon)
- `POST /books` - Add a new book (coming soon)
- `GET /books/:id` - View a book (coming soon)
- `GET /books/:id/edit` - Edit a book (coming soon)
- `PUT /books/:id` - Update a book (coming soon)
- `DELETE /books/:id` - Delete a book (coming soon)

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```
PORT=8080
SESSION_SECRET=your-secret-key-here
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit your changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Acknowledgments

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Tailwind CSS](https://tailwindcss.com/)
- [bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt) for password hashing
