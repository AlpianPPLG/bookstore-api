package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

type PaymentService struct {
	APIKey        string
	BaseURL       string
	WebhookSecret string
}

type PaymentRequest struct {
	OrderID     int           `json:"order_id"`
	Amount      float64       `json:"amount"`
	Currency    string        `json:"currency"`
	Description string        `json:"description"`
	Customer    Customer      `json:"customer"`
	Items       []PaymentItem `json:"items"`
}

type Customer struct {
	Email string `json:"email"`
	Name  string `json:"name"`
	Phone string `json:"phone,omitempty"`
}

type PaymentItem struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

type PaymentResponse struct {
	ID         string    `json:"id"`
	Status     string    `json:"status"`
	Amount     float64   `json:"amount"`
	Currency   string    `json:"currency"`
	PaymentURL string    `json:"payment_url"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type PaymentStatus struct {
	ID            string     `json:"id"`
	Status        string     `json:"status"`
	Amount        float64    `json:"amount"`
	Currency      string     `json:"currency"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	FailureReason string     `json:"failure_reason,omitempty"`
}

type WebhookEvent struct {
	ID        string        `json:"id"`
	Type      string        `json:"type"`
	Data      PaymentStatus `json:"data"`
	CreatedAt time.Time     `json:"created_at"`
}

func NewPaymentService() *PaymentService {
	return &PaymentService{
		APIKey:        os.Getenv("PAYMENT_API_KEY"),
		BaseURL:       os.Getenv("PAYMENT_BASE_URL"),
		WebhookSecret: os.Getenv("PAYMENT_WEBHOOK_SECRET"),
	}
}

func (ps *PaymentService) CreatePayment(paymentReq PaymentRequest) (*PaymentResponse, error) {
	// Convert to payment gateway format
	gatewayReq := map[string]interface{}{
		"amount":       paymentReq.Amount,
		"currency":     paymentReq.Currency,
		"description":  paymentReq.Description,
		"order_id":     paymentReq.OrderID,
		"customer":     paymentReq.Customer,
		"items":        paymentReq.Items,
		"redirect_url": os.Getenv("PAYMENT_SUCCESS_URL"),
		"webhook_url":  os.Getenv("PAYMENT_WEBHOOK_URL"),
	}

	jsonData, err := json.Marshal(gatewayReq)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", ps.BaseURL+"/payments", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ps.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("payment gateway error: %d", resp.StatusCode)
	}

	var paymentResp PaymentResponse
	err = json.NewDecoder(resp.Body).Decode(&paymentResp)
	if err != nil {
		return nil, err
	}

	return &paymentResp, nil
}

func (ps *PaymentService) GetPaymentStatus(paymentID string) (*PaymentStatus, error) {
	req, err := http.NewRequest("GET", ps.BaseURL+"/payments/"+paymentID, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+ps.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("payment gateway error: %d", resp.StatusCode)
	}

	var paymentStatus PaymentStatus
	err = json.NewDecoder(resp.Body).Decode(&paymentStatus)
	if err != nil {
		return nil, err
	}

	return &paymentStatus, nil
}

func (ps *PaymentService) RefundPayment(paymentID string, amount *float64) error {
	refundReq := map[string]interface{}{
		"amount": amount, // nil for full refund
	}

	jsonData, err := json.Marshal(refundReq)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", ps.BaseURL+"/payments/"+paymentID+"/refund", bytes.NewBuffer(jsonData))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+ps.APIKey)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refund failed: %d", resp.StatusCode)
	}

	return nil
}

func (ps *PaymentService) VerifyWebhook(signature string, payload []byte) bool {
	// Implement webhook signature verification
	// This is a simplified version - in production, use proper HMAC verification
	expectedSignature := ps.WebhookSecret
	return signature == expectedSignature
}

func (ps *PaymentService) ProcessWebhook(payload []byte) (*WebhookEvent, error) {
	var event WebhookEvent
	err := json.Unmarshal(payload, &event)
	if err != nil {
		return nil, err
	}

	// Process different event types
	switch event.Type {
	case "payment.completed":
		// Update order status to confirmed
		// Send confirmation email
		// Update inventory
	case "payment.failed":
		// Update order status to failed
		// Send failure notification
		// Restore inventory
	case "payment.refunded":
		// Update order status to refunded
		// Send refund notification
		// Restore inventory
	}

	return &event, nil
}

// Mock payment service for testing
type MockPaymentService struct{}

func (mps *MockPaymentService) CreatePayment(paymentReq PaymentRequest) (*PaymentResponse, error) {
	return &PaymentResponse{
		ID:         "mock_payment_" + fmt.Sprintf("%d", time.Now().Unix()),
		Status:     "pending",
		Amount:     paymentReq.Amount,
		Currency:   paymentReq.Currency,
		PaymentURL: "https://mock-payment.com/pay/mock_payment_123",
		ExpiresAt:  time.Now().Add(24 * time.Hour),
		CreatedAt:  time.Now(),
	}, nil
}

func (mps *MockPaymentService) GetPaymentStatus(paymentID string) (*PaymentStatus, error) {
	return &PaymentStatus{
		ID:       paymentID,
		Status:   "completed",
		Amount:   100000.0,
		Currency: "IDR",
		PaidAt:   &[]time.Time{time.Now()}[0],
	}, nil
}
