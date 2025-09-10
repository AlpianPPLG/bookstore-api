package services

import (
	"fmt"
	"net/smtp"
	"os"
)

type EmailService struct {
	smtpHost string
	smtpPort string
	username string
	password string
	from     string
}

func NewEmailService() *EmailService {
	return &EmailService{
		smtpHost: getEnv("SMTP_HOST", "smtp.gmail.com"),
		smtpPort: getEnv("SMTP_PORT", "587"),
		username: getEnv("SMTP_USERNAME", ""),
		password: getEnv("SMTP_PASSWORD", ""),
		from:     getEnv("SMTP_FROM", ""),
	}
}

func (es *EmailService) SendWelcomeEmail(to, username string) error {
	subject := "Welcome to Bookstore API!"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Welcome %s!</h2>
			<p>Thank you for registering with our bookstore API.</p>
			<p>You can now browse and purchase books from our collection.</p>
			<p>Happy reading!</p>
		</body>
		</html>
	`, username)

	return es.sendEmail(to, subject, body)
}

func (es *EmailService) SendOrderConfirmation(to, username string, orderID int, totalAmount float64) error {
	subject := "Order Confirmation"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Order Confirmed!</h2>
			<p>Hello %s,</p>
			<p>Your order #%d has been confirmed.</p>
			<p>Total Amount: $%.2f</p>
			<p>We'll notify you when your order ships.</p>
		</body>
		</html>
	`, username, orderID, totalAmount)

	return es.sendEmail(to, subject, body)
}

func (es *EmailService) SendLowStockAlert(bookTitle string, currentStock int) error {
	subject := "Low Stock Alert"
	body := fmt.Sprintf(`
		<html>
		<body>
			<h2>Low Stock Alert</h2>
			<p>Book: %s</p>
			<p>Current Stock: %d</p>
			<p>Please restock this item soon.</p>
		</body>
		</html>
	`, bookTitle, currentStock)

	// Send to admin email
	adminEmail := getEnv("ADMIN_EMAIL", "")
	if adminEmail == "" {
		return fmt.Errorf("admin email not configured")
	}

	return es.sendEmail(adminEmail, subject, body)
}

func (es *EmailService) sendEmail(to, subject, body string) error {
	auth := smtp.PlainAuth("", es.username, es.password, es.smtpHost)

	msg := []byte(fmt.Sprintf("To: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s", to, subject, body))

	addr := fmt.Sprintf("%s:%s", es.smtpHost, es.smtpPort)
	return smtp.SendMail(addr, auth, es.from, []string{to}, msg)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
