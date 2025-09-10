package routes

import (
	"bookstore-api/database"
	"bookstore-api/handlers"
	"bookstore-api/middleware"
	"bookstore-api/models"
	"net/http"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	// Initialize services
	categoryService := &models.CategoryService{DB: database.DB}
	bookService := &models.BookService{DB: database.DB}

	// Initialize handlers
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	bookHandler := handlers.NewBookHandler(bookService)

	// Create router
	router := mux.NewRouter()

	// Apply middleware
	router.Use(middleware.Logging)
	router.Use(middleware.CORS)

	// Health check endpoint
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success": true, "message": "API is running"}`))
	}).Methods("GET")

	// Category routes
	categoryRouter := router.PathPrefix("/categories").Subrouter()
	categoryRouter.HandleFunc("", categoryHandler.GetAllCategories).Methods("GET")
	categoryRouter.HandleFunc("/{id:[0-9]+}", categoryHandler.GetCategoryByID).Methods("GET")
	categoryRouter.HandleFunc("", categoryHandler.CreateCategory).Methods("POST")
	categoryRouter.HandleFunc("/{id:[0-9]+}", categoryHandler.UpdateCategory).Methods("PUT")
	categoryRouter.HandleFunc("/{id:[0-9]+}", categoryHandler.DeleteCategory).Methods("DELETE")

	// Book routes
	bookRouter := router.PathPrefix("/books").Subrouter()
	bookRouter.HandleFunc("", bookHandler.GetAllBooks).Methods("GET")
	bookRouter.HandleFunc("/{id:[0-9]+}", bookHandler.GetBookByID).Methods("GET")
	bookRouter.HandleFunc("", bookHandler.CreateBook).Methods("POST")
	bookRouter.HandleFunc("/{id:[0-9]+}", bookHandler.UpdateBook).Methods("PUT")
	bookRouter.HandleFunc("/{id:[0-9]+}", bookHandler.DeleteBook).Methods("DELETE")

	return router
}
