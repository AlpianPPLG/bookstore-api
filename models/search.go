package models

import (
	"database/sql"
	"strings"
)

type BookFilter struct {
	CategoryID *int     `json:"category_id,omitempty"`
	Title      string   `json:"title,omitempty"`
	Author     string   `json:"author,omitempty"`
	MinPrice   *float64 `json:"min_price,omitempty"`
	MaxPrice   *float64 `json:"max_price,omitempty"`
	InStock    *bool    `json:"in_stock,omitempty"`
	SortBy     string   `json:"sort_by,omitempty"`    // title, author, price, created_at
	SortOrder  string   `json:"sort_order,omitempty"` // asc, desc
}

func (bs *BookService) SearchBooks(filter BookFilter, offset, limit int) ([]Book, int, error) {
	query := `SELECT b.id, b.title, b.author, b.price, b.stock, b.category_id, b.created_at, b.updated_at, c.name 
			  FROM books b 
			  LEFT JOIN categories c ON b.category_id = c.id 
			  WHERE 1=1`
	args := []interface{}{}

	// Apply filters
	if filter.CategoryID != nil {
		query += " AND b.category_id = ?"
		args = append(args, *filter.CategoryID)
	}

	if filter.Title != "" {
		query += " AND b.title LIKE ?"
		args = append(args, "%"+filter.Title+"%")
	}

	if filter.Author != "" {
		query += " AND b.author LIKE ?"
		args = append(args, "%"+filter.Author+"%")
	}

	if filter.MinPrice != nil {
		query += " AND b.price >= ?"
		args = append(args, *filter.MinPrice)
	}

	if filter.MaxPrice != nil {
		query += " AND b.price <= ?"
		args = append(args, *filter.MaxPrice)
	}

	if filter.InStock != nil && *filter.InStock {
		query += " AND b.stock > 0"
	}

	// Count total records
	countQuery := strings.Replace(query, "SELECT b.id, b.title, b.author, b.price, b.stock, b.category_id, b.created_at, b.updated_at, c.name", "SELECT COUNT(*)", 1)
	var total int
	err := bs.DB.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Apply sorting
	if filter.SortBy != "" {
		validSortFields := map[string]bool{
			"title": true, "author": true, "price": true, "created_at": true,
		}
		if validSortFields[filter.SortBy] {
			order := "ASC"
			if filter.SortOrder == "desc" {
				order = "DESC"
			}
			query += " ORDER BY b." + filter.SortBy + " " + order
		}
	} else {
		query += " ORDER BY b.title ASC"
	}

	// Apply pagination
	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := bs.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var books []Book
	for rows.Next() {
		var b Book
		var categoryName sql.NullString
		err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Price, &b.Stock, &b.CategoryID, &b.CreatedAt, &b.UpdatedAt, &categoryName)
		if err != nil {
			return nil, 0, err
		}

		if categoryName.Valid {
			b.Category = &Category{
				ID:   b.CategoryID,
				Name: categoryName.String,
			}
		}

		books = append(books, b)
	}

	return books, total, nil
}
