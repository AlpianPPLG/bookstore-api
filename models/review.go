package models

import (
	"database/sql"
	"errors"
	"time"
)

type Review struct {
	ID        int       `json:"id"`
	BookID    int       `json:"book_id"`
	UserID    int       `json:"user_id"`
	Rating    int       `json:"rating"` // 1-5 stars
	Comment   string    `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	User      *User     `json:"user,omitempty"`
}

type BookRating struct {
	BookID             int         `json:"book_id"`
	AverageRating      float64     `json:"average_rating"`
	TotalReviews       int         `json:"total_reviews"`
	RatingDistribution map[int]int `json:"rating_distribution"`
}

type ReviewService struct {
	DB *sql.DB
}

func (rs *ReviewService) Create(review *Review) (*Review, error) {
	// Validate rating
	if review.Rating < 1 || review.Rating > 5 {
		return nil, errors.New("rating must be between 1 and 5")
	}

	query := "INSERT INTO reviews (book_id, user_id, rating, comment) VALUES (?, ?, ?, ?)"
	result, err := rs.DB.Exec(query, review.BookID, review.UserID, review.Rating, review.Comment)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return rs.GetByID(int(id))
}

func (rs *ReviewService) GetByID(id int) (*Review, error) {
	query := `SELECT r.id, r.book_id, r.user_id, r.rating, r.comment, r.created_at, r.updated_at, u.username
			  FROM reviews r
			  LEFT JOIN users u ON r.user_id = u.id
			  WHERE r.id = ?`
	row := rs.DB.QueryRow(query, id)

	var r Review
	var username sql.NullString
	err := row.Scan(&r.ID, &r.BookID, &r.UserID, &r.Rating, &r.Comment, &r.CreatedAt, &r.UpdatedAt, &username)
	if err != nil {
		return nil, err
	}

	if username.Valid {
		r.User = &User{Username: username.String}
	}

	return &r, nil
}

func (rs *ReviewService) GetByBookID(bookID int, offset, limit int) ([]Review, int, error) {
	// Count total reviews
	var total int
	err := rs.DB.QueryRow("SELECT COUNT(*) FROM reviews WHERE book_id = ?", bookID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// Get reviews with pagination
	query := `SELECT r.id, r.book_id, r.user_id, r.rating, r.comment, r.created_at, r.updated_at, u.username
			  FROM reviews r
			  LEFT JOIN users u ON r.user_id = u.id
			  WHERE r.book_id = ?
			  ORDER BY r.created_at DESC
			  LIMIT ? OFFSET ?`

	rows, err := rs.DB.Query(query, bookID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var reviews []Review
	for rows.Next() {
		var r Review
		var username sql.NullString
		err := rows.Scan(&r.ID, &r.BookID, &r.UserID, &r.Rating, &r.Comment, &r.CreatedAt, &r.UpdatedAt, &username)
		if err != nil {
			return nil, 0, err
		}

		if username.Valid {
			r.User = &User{Username: username.String}
		}

		reviews = append(reviews, r)
	}

	return reviews, total, nil
}

func (rs *ReviewService) GetBookRating(bookID int) (*BookRating, error) {
	query := `SELECT 
				AVG(rating) as average_rating,
				COUNT(*) as total_reviews,
				SUM(CASE WHEN rating = 1 THEN 1 ELSE 0 END) as rating_1,
				SUM(CASE WHEN rating = 2 THEN 1 ELSE 0 END) as rating_2,
				SUM(CASE WHEN rating = 3 THEN 1 ELSE 0 END) as rating_3,
				SUM(CASE WHEN rating = 4 THEN 1 ELSE 0 END) as rating_4,
				SUM(CASE WHEN rating = 5 THEN 1 ELSE 0 END) as rating_5
			  FROM reviews WHERE book_id = ?`

	row := rs.DB.QueryRow(query, bookID)

	var rating BookRating
	var avgRating sql.NullFloat64
	var totalReviews int
	var r1, r2, r3, r4, r5 int

	err := row.Scan(&avgRating, &totalReviews, &r1, &r2, &r3, &r4, &r5)
	if err != nil {
		return nil, err
	}

	rating.BookID = bookID
	if avgRating.Valid {
		rating.AverageRating = avgRating.Float64
	}
	rating.TotalReviews = totalReviews
	rating.RatingDistribution = map[int]int{
		1: r1, 2: r2, 3: r3, 4: r4, 5: r5,
	}

	return &rating, nil
}
