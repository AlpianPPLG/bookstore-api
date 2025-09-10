package models

import (
	"database/sql"
	"time"
)

type InventoryAlert struct {
	ID           int       `json:"id"`
	BookID       int       `json:"book_id"`
	BookTitle    string    `json:"book_title"`
	CurrentStock int       `json:"current_stock"`
	MinThreshold int       `json:"min_threshold"`
	AlertType    string    `json:"alert_type"` // low_stock, out_of_stock, reorder
	CreatedAt    time.Time `json:"created_at"`
	IsResolved   bool      `json:"is_resolved"`
}

type StockMovement struct {
	ID           int       `json:"id"`
	BookID       int       `json:"book_id"`
	BookTitle    string    `json:"book_title"`
	MovementType string    `json:"movement_type"` // in, out, adjustment
	Quantity     int       `json:"quantity"`
	Reason       string    `json:"reason"`
	ReferenceID  int       `json:"reference_id"` // order_id, adjustment_id, etc.
	CreatedAt    time.Time `json:"created_at"`
	CreatedBy    int       `json:"created_by"`
}

type InventoryService struct {
	DB *sql.DB
}

func (is *InventoryService) CheckLowStock() ([]InventoryAlert, error) {
	query := `
		SELECT b.id, b.title, b.stock, 
			CASE 
				WHEN b.stock = 0 THEN 'out_of_stock'
				WHEN b.stock <= 5 THEN 'low_stock'
				ELSE 'normal'
			END as alert_type
		FROM books b
		WHERE b.stock <= 10
		ORDER BY b.stock ASC
	`

	rows, err := is.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []InventoryAlert
	for rows.Next() {
		var alert InventoryAlert
		err := rows.Scan(&alert.BookID, &alert.BookTitle, &alert.CurrentStock, &alert.AlertType)
		if err != nil {
			continue
		}
		alert.MinThreshold = 10
		alert.CreatedAt = time.Now()
		alert.IsResolved = false
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

func (is *InventoryService) RecordStockMovement(bookID, quantity int, movementType, reason string, referenceID, createdBy int) error {
	query := `
		INSERT INTO stock_movements (book_id, movement_type, quantity, reason, reference_id, created_by)
		VALUES (?, ?, ?, ?, ?, ?)
	`

	_, err := is.DB.Exec(query, bookID, movementType, quantity, reason, referenceID, createdBy)
	if err != nil {
		return err
	}

	// Update book stock
	updateQuery := "UPDATE books SET stock = stock + ? WHERE id = ?"
	_, err = is.DB.Exec(updateQuery, quantity, bookID)
	return err
}

func (is *InventoryService) GetStockMovements(bookID *int, limit, offset int) ([]StockMovement, error) {
	query := `
		SELECT sm.id, sm.book_id, b.title, sm.movement_type, sm.quantity, 
			sm.reason, sm.reference_id, sm.created_at, sm.created_by
		FROM stock_movements sm
		JOIN books b ON sm.book_id = b.id
		WHERE 1=1
	`
	args := []interface{}{}

	if bookID != nil {
		query += " AND sm.book_id = ?"
		args = append(args, *bookID)
	}

	query += " ORDER BY sm.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := is.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movements []StockMovement
	for rows.Next() {
		var movement StockMovement
		err := rows.Scan(&movement.ID, &movement.BookID, &movement.BookTitle,
			&movement.MovementType, &movement.Quantity, &movement.Reason,
			&movement.ReferenceID, &movement.CreatedAt, &movement.CreatedBy)
		if err != nil {
			continue
		}
		movements = append(movements, movement)
	}

	return movements, nil
}

func (is *InventoryService) GetInventoryReport() (map[string]interface{}, error) {
	query := `
		SELECT 
			COUNT(*) as total_books,
			SUM(stock) as total_stock,
			SUM(CASE WHEN stock = 0 THEN 1 ELSE 0 END) as out_of_stock,
			SUM(CASE WHEN stock > 0 AND stock <= 10 THEN 1 ELSE 0 END) as low_stock,
			SUM(CASE WHEN stock > 10 THEN 1 ELSE 0 END) as in_stock,
			AVG(stock) as avg_stock
		FROM books
	`

	row := is.DB.QueryRow(query)

	var report struct {
		TotalBooks int     `json:"total_books"`
		TotalStock int     `json:"total_stock"`
		OutOfStock int     `json:"out_of_stock"`
		LowStock   int     `json:"low_stock"`
		InStock    int     `json:"in_stock"`
		AvgStock   float64 `json:"avg_stock"`
	}

	err := row.Scan(&report.TotalBooks, &report.TotalStock, &report.OutOfStock,
		&report.LowStock, &report.InStock, &report.AvgStock)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_books":             report.TotalBooks,
		"total_stock":             report.TotalStock,
		"out_of_stock":            report.OutOfStock,
		"low_stock":               report.LowStock,
		"in_stock":                report.InStock,
		"avg_stock":               report.AvgStock,
		"low_stock_percentage":    float64(report.LowStock) / float64(report.TotalBooks) * 100,
		"out_of_stock_percentage": float64(report.OutOfStock) / float64(report.TotalBooks) * 100,
	}, nil
}

func (is *InventoryService) CreateInventoryAlert(bookID int, alertType string) error {
	query := `
		INSERT INTO inventory_alerts (book_id, alert_type, created_at, is_resolved)
		VALUES (?, ?, NOW(), false)
	`

	_, err := is.DB.Exec(query, bookID, alertType)
	return err
}

func (is *InventoryService) ResolveAlert(alertID int) error {
	query := "UPDATE inventory_alerts SET is_resolved = true WHERE id = ?"
	_, err := is.DB.Exec(query, alertID)
	return err
}
