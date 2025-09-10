package models

import (
	"database/sql"
	"time"
)

type Category struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CategoryService struct {
	DB *sql.DB
}

func (cs *CategoryService) GetAll() ([]Category, error) {
	query := "SELECT id, name, created_at, updated_at FROM categories ORDER BY name"
	rows, err := cs.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		err := rows.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}

	return categories, nil
}

func (cs *CategoryService) GetByID(id int) (*Category, error) {
	query := "SELECT id, name, created_at, updated_at FROM categories WHERE id = ?"
	row := cs.DB.QueryRow(query, id)

	var c Category
	err := row.Scan(&c.ID, &c.Name, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &c, nil
}

func (cs *CategoryService) Create(name string) (*Category, error) {
	query := "INSERT INTO categories (name) VALUES (?)"
	result, err := cs.DB.Exec(query, name)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return cs.GetByID(int(id))
}

func (cs *CategoryService) Update(id int, name string) (*Category, error) {
	query := "UPDATE categories SET name = ? WHERE id = ?"
	_, err := cs.DB.Exec(query, name, id)
	if err != nil {
		return nil, err
	}

	return cs.GetByID(id)
}

func (cs *CategoryService) Delete(id int) error {
	query := "DELETE FROM categories WHERE id = ?"
	_, err := cs.DB.Exec(query, id)
	return err
}
