package models

import (
	"database/sql"
	"time"
)

type CartItem struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	BookID    int       `json:"book_id"`
	Quantity  int       `json:"quantity"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Book      *Book     `json:"book,omitempty"`
}

type Order struct {
	ID          int         `json:"id"`
	UserID      int         `json:"user_id"`
	TotalAmount float64     `json:"total_amount"`
	Status      string      `json:"status"` // pending, confirmed, shipped, delivered, cancelled
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	Items       []OrderItem `json:"items,omitempty"`
}

type OrderItem struct {
	ID       int     `json:"id"`
	OrderID  int     `json:"order_id"`
	BookID   int     `json:"book_id"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Book     *Book   `json:"book,omitempty"`
}

type CartService struct {
	DB *sql.DB
}

func (cs *CartService) AddToCart(userID, bookID, quantity int) error {
	// Check if item already exists in cart
	var existingQuantity int
	err := cs.DB.QueryRow("SELECT quantity FROM cart_items WHERE user_id = ? AND book_id = ?", userID, bookID).Scan(&existingQuantity)

	if err == sql.ErrNoRows {
		// Add new item
		query := "INSERT INTO cart_items (user_id, book_id, quantity) VALUES (?, ?, ?)"
		_, err = cs.DB.Exec(query, userID, bookID, quantity)
	} else if err == nil {
		// Update existing item
		query := "UPDATE cart_items SET quantity = quantity + ? WHERE user_id = ? AND book_id = ?"
		_, err = cs.DB.Exec(query, quantity, userID, bookID)
	}

	return err
}

func (cs *CartService) GetCart(userID int) ([]CartItem, error) {
	query := `SELECT ci.id, ci.user_id, ci.book_id, ci.quantity, ci.created_at, ci.updated_at,
			  b.title, b.author, b.price, b.stock
			  FROM cart_items ci
			  LEFT JOIN books b ON ci.book_id = b.id
			  WHERE ci.user_id = ?
			  ORDER BY ci.created_at DESC`

	rows, err := cs.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []CartItem
	for rows.Next() {
		var item CartItem
		var title, author sql.NullString
		var price sql.NullFloat64
		var stock sql.NullInt32

		err := rows.Scan(&item.ID, &item.UserID, &item.BookID, &item.Quantity, &item.CreatedAt, &item.UpdatedAt,
			&title, &author, &price, &stock)
		if err != nil {
			return nil, err
		}

		if title.Valid {
			item.Book = &Book{
				ID:     item.BookID,
				Title:  title.String,
				Author: author.String,
				Price:  price.Float64,
				Stock:  int(stock.Int32),
			}
		}

		items = append(items, item)
	}

	return items, nil
}

func (cs *CartService) UpdateQuantity(userID, bookID, quantity int) error {
	if quantity <= 0 {
		// Remove item if quantity is 0 or negative
		query := "DELETE FROM cart_items WHERE user_id = ? AND book_id = ?"
		_, err := cs.DB.Exec(query, userID, bookID)
		return err
	}

	query := "UPDATE cart_items SET quantity = ? WHERE user_id = ? AND book_id = ?"
	_, err := cs.DB.Exec(query, quantity, userID, bookID)
	return err
}

func (cs *CartService) RemoveFromCart(userID, bookID int) error {
	query := "DELETE FROM cart_items WHERE user_id = ? AND book_id = ?"
	_, err := cs.DB.Exec(query, userID, bookID)
	return err
}

func (cs *CartService) ClearCart(userID int) error {
	query := "DELETE FROM cart_items WHERE user_id = ?"
	_, err := cs.DB.Exec(query, userID)
	return err
}
