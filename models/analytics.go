package models

import (
	"database/sql"
	"time"
)

type Analytics struct {
	TotalBooks        int     `json:"total_books"`
	TotalUsers        int     `json:"total_users"`
	TotalOrders       int     `json:"total_orders"`
	TotalRevenue      float64 `json:"total_revenue"`
	BooksSold         int     `json:"books_sold"`
	AverageOrderValue float64 `json:"average_order_value"`
}

type SalesReport struct {
	Date      string  `json:"date"`
	Orders    int     `json:"orders"`
	Revenue   float64 `json:"revenue"`
	BooksSold int     `json:"books_sold"`
}

type TopSellingBook struct {
	BookID   int     `json:"book_id"`
	Title    string  `json:"title"`
	Author   string  `json:"author"`
	Quantity int     `json:"quantity_sold"`
	Revenue  float64 `json:"revenue"`
}

type UserActivity struct {
	UserID      int       `json:"user_id"`
	Username    string    `json:"username"`
	LastLogin   time.Time `json:"last_login"`
	TotalOrders int       `json:"total_orders"`
	TotalSpent  float64   `json:"total_spent"`
	IsActive    bool      `json:"is_active"`
}

type AnalyticsService struct {
	DB *sql.DB
}

func (as *AnalyticsService) GetDashboardStats() (*Analytics, error) {
	query := `
		SELECT 
			(SELECT COUNT(*) FROM books) as total_books,
			(SELECT COUNT(*) FROM users) as total_users,
			(SELECT COUNT(*) FROM orders) as total_orders,
			(SELECT COALESCE(SUM(total_amount), 0) FROM orders WHERE status != 'cancelled') as total_revenue,
			(SELECT COALESCE(SUM(quantity), 0) FROM order_items oi 
			 JOIN orders o ON oi.order_id = o.id WHERE o.status != 'cancelled') as books_sold
	`

	row := as.DB.QueryRow(query)

	var analytics Analytics
	err := row.Scan(&analytics.TotalBooks, &analytics.TotalUsers, &analytics.TotalOrders,
		&analytics.TotalRevenue, &analytics.BooksSold)
	if err != nil {
		return nil, err
	}

	if analytics.TotalOrders > 0 {
		analytics.AverageOrderValue = analytics.TotalRevenue / float64(analytics.TotalOrders)
	}

	return &analytics, nil
}

func (as *AnalyticsService) GetSalesReport(startDate, endDate string) ([]SalesReport, error) {
	query := `
		SELECT 
			DATE(o.created_at) as date,
			COUNT(*) as orders,
			COALESCE(SUM(o.total_amount), 0) as revenue,
			COALESCE(SUM(oi.quantity), 0) as books_sold
		FROM orders o
		LEFT JOIN order_items oi ON o.id = oi.order_id
		WHERE o.created_at BETWEEN ? AND ? AND o.status != 'cancelled'
		GROUP BY DATE(o.created_at)
		ORDER BY date DESC
	`

	rows, err := as.DB.Query(query, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reports []SalesReport
	for rows.Next() {
		var report SalesReport
		err := rows.Scan(&report.Date, &report.Orders, &report.Revenue, &report.BooksSold)
		if err != nil {
			return nil, err
		}
		reports = append(reports, report)
	}

	return reports, nil
}

func (as *AnalyticsService) GetTopSellingBooks(limit int) ([]TopSellingBook, error) {
	query := `
		SELECT 
			b.id as book_id,
			b.title,
			b.author,
			SUM(oi.quantity) as quantity_sold,
			SUM(oi.quantity * oi.price) as revenue
		FROM books b
		JOIN order_items oi ON b.id = oi.book_id
		JOIN orders o ON oi.order_id = o.id
		WHERE o.status != 'cancelled'
		GROUP BY b.id, b.title, b.author
		ORDER BY quantity_sold DESC
		LIMIT ?
	`

	rows, err := as.DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []TopSellingBook
	for rows.Next() {
		var book TopSellingBook
		err := rows.Scan(&book.BookID, &book.Title, &book.Author, &book.Quantity, &book.Revenue)
		if err != nil {
			return nil, err
		}
		books = append(books, book)
	}

	return books, nil
}

func (as *AnalyticsService) GetUserActivity() ([]UserActivity, error) {
	query := `
		SELECT 
			u.id as user_id,
			u.username,
			u.updated_at as last_login,
			COUNT(o.id) as total_orders,
			COALESCE(SUM(o.total_amount), 0) as total_spent,
			u.is_active
		FROM users u
		LEFT JOIN orders o ON u.id = o.user_id AND o.status != 'cancelled'
		GROUP BY u.id, u.username, u.updated_at, u.is_active
		ORDER BY total_spent DESC
	`

	rows, err := as.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var activities []UserActivity
	for rows.Next() {
		var activity UserActivity
		err := rows.Scan(&activity.UserID, &activity.Username, &activity.LastLogin,
			&activity.TotalOrders, &activity.TotalSpent, &activity.IsActive)
		if err != nil {
			return nil, err
		}
		activities = append(activities, activity)
	}

	return activities, nil
}
