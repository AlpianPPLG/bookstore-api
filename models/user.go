package models

import (
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"` // admin, customer
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserService struct {
	DB *sql.DB
}

func (us *UserService) Create(user *User) (*User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	query := "INSERT INTO users (username, email, password, role, is_active) VALUES (?, ?, ?, ?, ?)"
	result, err := us.DB.Exec(query, user.Username, user.Email, string(hashedPassword), user.Role, user.IsActive)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return us.GetByID(int(id))
}

func (us *UserService) GetByID(id int) (*User, error) {
	query := "SELECT id, username, email, password, role, is_active, created_at, updated_at FROM users WHERE id = ?"
	row := us.DB.QueryRow(query, id)

	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (us *UserService) GetByEmail(email string) (*User, error) {
	query := "SELECT id, username, email, password, role, is_active, created_at, updated_at FROM users WHERE email = ?"
	row := us.DB.QueryRow(query, email)

	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.Password, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &u, nil
}

func (us *UserService) ValidatePassword(user *User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	return err == nil
}
