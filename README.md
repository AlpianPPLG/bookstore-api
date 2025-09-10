# Bookstore API

A RESTful API built with Go for managing books and categories in a bookstore system.

## Features

### Core Features
- **CRUD Operations for Books**: Create, read, update, and delete books
- **CRUD Operations for Categories**: Create, read, update, and delete categories
- **Book-Category Relationship**: One-to-many relationship between categories and books
- **Advanced Filtering & Search**: Filter books by category, title, author, price range, and stock status
- **Pagination**: Efficient pagination for large datasets

### Authentication & Authorization
- **JWT Authentication**: Secure token-based authentication
- **User Management**: User registration and role-based access control
- **Admin & Customer Roles**: Different permission levels for different user types

### E-commerce Features
- **Shopping Cart**: Add, update, and remove items from cart
- **Order Management**: Complete order processing system
- **Book Reviews & Ratings**: User reviews and rating system with statistics

### Advanced Features
- **File Upload**: Book cover image uploads with validation
- **Redis Caching**: High-performance caching for better response times
- **Rate Limiting**: API rate limiting to prevent abuse
- **Email Notifications**: Automated email notifications for orders and alerts
- **Request Logging**: Comprehensive request logging and monitoring

### Technical Features
- **MySQL Database**: Robust relational database with proper indexing
- **CORS Support**: Cross-origin resource sharing enabled
- **Input Validation**: Comprehensive data validation and sanitization
- **Error Handling**: Proper HTTP status codes and error messages

## Prerequisites

- Go 1.21 or higher
- MySQL 5.7 or higher
- Git

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd bookstore-api
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Set up MySQL database**
   - Create a MySQL database named `bookstore`
   - Run the SQL scripts in the `scripts/` directory:
     ```bash
     mysql -u root -p < scripts/init_database.sql
     ```

4. **Configure environment variables**
   - Copy `env.example` to `.env`
   - Update the database configuration:
     ```env
     DB_HOST=localhost
     DB_PORT=3306
     DB_USER=root
     DB_PASSWORD=your_password
     DB_NAME=bookstore
     SERVER_PORT=8080
     ```

5. **Run the application**
   ```bash
   go run main.go
   ```

The API will be available at `http://localhost:8080`

## API Endpoints

### Health Check
- `GET /health` - Check if the API is running

### Categories
- `GET /categories` - Get all categories
- `GET /categories/{id}` - Get category by ID
- `POST /categories` - Create a new category
- `PUT /categories/{id}` - Update category
- `DELETE /categories/{id}` - Delete category

### Books
- `GET /books` - Get all books
- `GET /books?category_id={id}` - Get books filtered by category
- `GET /books/{id}` - Get book by ID
- `POST /books` - Create a new book
- `PUT /books/{id}` - Update book
- `DELETE /books/{id}` - Delete book

## Request/Response Examples

### Create Category
```bash
POST /categories
Content-Type: application/json

{
  "name": "Fiksi"
}
```

### Create Book
```bash
POST /books
Content-Type: application/json

{
  "title": "The Great Gatsby",
  "author": "F. Scott Fitzgerald",
  "price": 150000.00,
  "stock": 20,
  "category_id": 1
}
```

### Filter Books by Category
```bash
GET /books?category_id=1
```

## Database Schema

### Categories Table
| Field | Type | Constraint |
|-------|------|------------|
| id | INT | PK, AUTO_INCREMENT |
| name | VARCHAR(100) | NOT NULL, UNIQUE |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP |

### Books Table
| Field | Type | Constraint |
|-------|------|------------|
| id | INT | PK, AUTO_INCREMENT |
| title | VARCHAR(255) | NOT NULL |
| author | VARCHAR(255) | NOT NULL |
| price | DECIMAL(10,2) | NOT NULL |
| stock | INT | NOT NULL |
| category_id | INT | FK → categories.id |
| created_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP |
| updated_at | TIMESTAMP | DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP |

## Testing with Postman

1. Import the Postman collection from `postman/Bookstore_API.postman_collection.json`
2. Set the `base_url` variable to `http://localhost:8080`
3. Run the requests to test the API endpoints

## Project Structure

```
bookstore-api/
├── database/
│   └── connection.go          # Database connection and configuration
├── handlers/
│   ├── book_handler.go        # HTTP handlers for books
│   └── category_handler.go    # HTTP handlers for categories
├── middleware/
│   ├── cors.go               # CORS middleware
│   └── logging.go            # Request logging middleware
├── models/
│   ├── book.go               # Book model and service
│   └── category.go           # Category model and service
├── postman/
│   └── Bookstore_API.postman_collection.json
├── routes/
│   └── routes.go             # Route definitions
├── scripts/
│   ├── 001_create_categories_table.sql
│   ├── 002_create_books_table.sql
│   └── init_database.sql
├── env.example               # Environment variables template
├── go.mod                    # Go module file
├── main.go                   # Application entry point
└── README.md                 # This file
```

## Error Handling

The API returns appropriate HTTP status codes and error messages:

- `200 OK` - Successful GET, PUT requests
- `201 Created` - Successful POST requests
- `400 Bad Request` - Invalid request data
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server errors

## Development

To run in development mode with auto-reload:

```bash
# Install air for hot reloading
go install github.com/cosmtrek/air@latest

# Run with air
air
```

## License

This project is licensed under the MIT License.
