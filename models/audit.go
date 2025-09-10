package models

import (
	"database/sql"
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID         int       `json:"id"`
	UserID     *int      `json:"user_id,omitempty"`
	Action     string    `json:"action"`
	Resource   string    `json:"resource"`
	ResourceID *int      `json:"resource_id,omitempty"`
	OldValues  string    `json:"old_values,omitempty"`
	NewValues  string    `json:"new_values,omitempty"`
	IPAddress  string    `json:"ip_address"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
}

type AuditService struct {
	DB *sql.DB
}

func (as *AuditService) Log(userID *int, action, resource string, resourceID *int, oldValues, newValues interface{}, ipAddress, userAgent string) error {
	var oldJSON, newJSON string

	if oldValues != nil {
		oldBytes, err := json.Marshal(oldValues)
		if err != nil {
			oldJSON = ""
		} else {
			oldJSON = string(oldBytes)
		}
	}

	if newValues != nil {
		newBytes, err := json.Marshal(newValues)
		if err != nil {
			newJSON = ""
		} else {
			newJSON = string(newBytes)
		}
	}

	query := `
		INSERT INTO audit_logs (user_id, action, resource, resource_id, old_values, new_values, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := as.DB.Exec(query, userID, action, resource, resourceID, oldJSON, newJSON, ipAddress, userAgent)
	return err
}

func (as *AuditService) GetAuditLogs(userID *int, resource string, limit, offset int) ([]AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource, resource_id, old_values, new_values, 
			ip_address, user_agent, created_at
		FROM audit_logs
		WHERE 1=1
	`
	args := []interface{}{}

	if userID != nil {
		query += " AND user_id = ?"
		args = append(args, *userID)
	}

	if resource != "" {
		query += " AND resource = ?"
		args = append(args, resource)
	}

	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := as.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID,
			&log.OldValues, &log.NewValues, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func (as *AuditService) GetUserActivity(userID int, days int) ([]AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource, resource_id, old_values, new_values,
			ip_address, user_agent, created_at
		FROM audit_logs
		WHERE user_id = ? AND created_at >= DATE_SUB(NOW(), INTERVAL ? DAY)
		ORDER BY created_at DESC
	`

	rows, err := as.DB.Query(query, userID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID,
			&log.OldValues, &log.NewValues, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func (as *AuditService) GetResourceHistory(resource string, resourceID int) ([]AuditLog, error) {
	query := `
		SELECT id, user_id, action, resource, resource_id, old_values, new_values,
			ip_address, user_agent, created_at
		FROM audit_logs
		WHERE resource = ? AND resource_id = ?
		ORDER BY created_at ASC
	`

	rows, err := as.DB.Query(query, resource, resourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		err := rows.Scan(&log.ID, &log.UserID, &log.Action, &log.Resource, &log.ResourceID,
			&log.OldValues, &log.NewValues, &log.IPAddress, &log.UserAgent, &log.CreatedAt)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}

	return logs, nil
}

// Audit action constants
const (
	ActionCreate   = "CREATE"
	ActionRead     = "READ"
	ActionUpdate   = "UPDATE"
	ActionDelete   = "DELETE"
	ActionLogin    = "LOGIN"
	ActionLogout   = "LOGOUT"
	ActionRegister = "REGISTER"
	ActionUpload   = "UPLOAD"
	ActionDownload = "DOWNLOAD"
	ActionExport   = "EXPORT"
	ActionImport   = "IMPORT"
)

// Resource constants
const (
	ResourceBook     = "book"
	ResourceCategory = "category"
	ResourceUser     = "user"
	ResourceOrder    = "order"
	ResourceReview   = "review"
	ResourceCart     = "cart"
	ResourceFile     = "file"
)
