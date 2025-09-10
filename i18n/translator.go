package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Translator struct {
	locale       string
	translations map[string]map[string]string
}

type Translation struct {
	Key    string `json:"key"`
	Value  string `json:"value"`
	Locale string `json:"locale"`
}

func NewTranslator(locale string) (*Translator, error) {
	translator := &Translator{
		locale:       locale,
		translations: make(map[string]map[string]string),
	}

	// Load translations from files
	err := translator.loadTranslations()
	if err != nil {
		return nil, err
	}

	return translator, nil
}

func (t *Translator) loadTranslations() error {
	locales := []string{"en", "id", "es", "fr", "de"}

	for _, locale := range locales {
		filePath := filepath.Join("i18n", "locales", locale+".json")
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue // Skip if file doesn't exist
		}

		var translations map[string]string
		err = json.Unmarshal(data, &translations)
		if err != nil {
			continue
		}

		t.translations[locale] = translations
	}

	return nil
}

func (t *Translator) T(key string, params ...interface{}) string {
	translations, exists := t.translations[t.locale]
	if !exists {
		// Fallback to English
		translations = t.translations["en"]
	}

	text, exists := translations[key]
	if !exists {
		// Return key if translation not found
		return key
	}

	// Simple parameter replacement
	if len(params) > 0 {
		for i, param := range params {
			placeholder := "{" + string(rune('0'+i)) + "}"
			text = strings.ReplaceAll(text, placeholder, "%v")
			text = strings.ReplaceAll(text, "%v", fmt.Sprintf("%v", param))
		}
	}

	return text
}

func (t *Translator) SetLocale(locale string) {
	t.locale = locale
}

func (t *Translator) GetLocale() string {
	return t.locale
}

// Supported locales
var SupportedLocales = []string{"en", "id", "es", "fr", "de"}

func IsValidLocale(locale string) bool {
	for _, supported := range SupportedLocales {
		if locale == supported {
			return true
		}
	}
	return false
}

// Translation keys
const (
	// Common
	KeySuccess         = "common.success"
	KeyError           = "common.error"
	KeyNotFound        = "common.not_found"
	KeyUnauthorized    = "common.unauthorized"
	KeyForbidden       = "common.forbidden"
	KeyValidationError = "common.validation_error"

	// Books
	KeyBookCreated        = "books.created"
	KeyBookUpdated        = "books.updated"
	KeyBookDeleted        = "books.deleted"
	KeyBookNotFound       = "books.not_found"
	KeyBookTitleRequired  = "books.title_required"
	KeyBookAuthorRequired = "books.author_required"
	KeyBookPriceRequired  = "books.price_required"
	KeyBookStockRequired  = "books.stock_required"

	// Categories
	KeyCategoryCreated      = "categories.created"
	KeyCategoryUpdated      = "categories.updated"
	KeyCategoryDeleted      = "categories.deleted"
	KeyCategoryNotFound     = "categories.not_found"
	KeyCategoryNameRequired = "categories.name_required"

	// Users
	KeyUserRegistered     = "users.registered"
	KeyUserLoggedIn       = "users.logged_in"
	KeyUserLoggedOut      = "users.logged_out"
	KeyUserNotFound       = "users.not_found"
	KeyInvalidCredentials = "users.invalid_credentials"
	KeyEmailRequired      = "users.email_required"
	KeyPasswordRequired   = "users.password_required"

	// Orders
	KeyOrderCreated   = "orders.created"
	KeyOrderUpdated   = "orders.updated"
	KeyOrderCancelled = "orders.cancelled"
	KeyOrderNotFound  = "orders.not_found"
	KeyOrderConfirmed = "orders.confirmed"
	KeyOrderShipped   = "orders.shipped"
	KeyOrderDelivered = "orders.delivered"

	// Cart
	KeyItemAddedToCart     = "cart.item_added"
	KeyItemRemovedFromCart = "cart.item_removed"
	KeyCartUpdated         = "cart.updated"
	KeyCartCleared         = "cart.cleared"
	KeyCartEmpty           = "cart.empty"

	// Reviews
	KeyReviewCreated  = "reviews.created"
	KeyReviewUpdated  = "reviews.updated"
	KeyReviewDeleted  = "reviews.deleted"
	KeyReviewNotFound = "reviews.not_found"
	KeyRatingRequired = "reviews.rating_required"
	KeyRatingInvalid  = "reviews.rating_invalid"

	// Payment
	KeyPaymentCreated   = "payment.created"
	KeyPaymentCompleted = "payment.completed"
	KeyPaymentFailed    = "payment.failed"
	KeyPaymentRefunded  = "payment.refunded"
	KeyPaymentPending   = "payment.pending"

	// Notifications
	KeyLowStockAlert     = "notifications.low_stock"
	KeyOrderConfirmation = "notifications.order_confirmation"
	KeyWelcomeEmail      = "notifications.welcome"
	KeyPasswordReset     = "notifications.password_reset"
)
