package models

import (
	"database/sql"
	"time"
)

type Book struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Author     string    `json:"author"`
	Price      float64   `json:"price"`
	Stock      int       `json:"stock"`
	CategoryID int       `json:"category_id"`
	Category   *Category `json:"category,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type BookService struct {
	DB *sql.DB
}

func (bs *BookService) GetAll(categoryID *int) ([]Book, error) {
	query := "SELECT b.id, b.title, b.author, b.price, b.stock, b.category_id, b.created_at, b.updated_at, c.name FROM books b LEFT JOIN categories c ON b.category_id = c.id"
	args := []interface{}{}

	if categoryID != nil {
		query += " WHERE b.category_id = ?"
		args = append(args, *categoryID)
	}

	query += " ORDER BY b.title"

	rows, err := bs.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		var categoryName sql.NullString
		err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CategoryID, &b.CreatedAt, &b.UpdatedAt, &categoryName)
		if err != nil {
			return nil, err
		}

		if categoryName.Valid {
			b.Category = &Category{
				ID:   b.CategoryID,
				Name: categoryName.String,
			}
		}

		books = append(books, b)
	}

	return books, nil
}

func (bs *BookService) GetByID(id int) (*Book, error) {
	query := `SELECT b.id, b.title, b.author, b.price, b.stock, b.category_id, b.created_at, b.updated_at, c.name 
			  FROM books b 
			  LEFT JOIN categories c ON b.category_id = c.id 
			  WHERE b.id = ?`
	row := bs.DB.QueryRow(query, id)

	var b Book
	var categoryName sql.NullString
	err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CategoryID, &b.CreatedAt, &b.UpdatedAt, &categoryName)
	if err != nil {
		return nil, err
	}

	if categoryName.Valid {
		b.Category = &Category{
			ID:   b.CategoryID,
			Name: categoryName.String,
		}
	}

	return &b, nil
}

func (bs *BookService) Create(book *Book) (*Book, error) {
	query := "INSERT INTO books (title, author, price, stock, category_id) VALUES (?, ?, ?, ?, ?)"
	result, err := bs.DB.Exec(query, book.Title, book.Author, book.Price, book.Stock, book.CategoryID)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return bs.GetByID(int(id))
}

func (bs *BookService) Update(id int, book *Book) (*Book, error) {
	query := "UPDATE books SET title = ?, author = ?, price = ?, stock = ?, category_id = ? WHERE id = ?"
	_, err := bs.DB.Exec(query, book.Title, book.Author, book.Price, book.Stock, book.CategoryID, id)
	if err != nil {
		return nil, err
	}

	return bs.GetByID(id)
}

func (bs *BookService) Delete(id int) error {
	query := "DELETE FROM books WHERE id = ?"
	_, err := bs.DB.Exec(query, id)
	return err
}
