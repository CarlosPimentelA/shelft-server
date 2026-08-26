package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"pdf-reader/internal/auth"
	handler "pdf-reader/internal/handler/books"
	"pdf-reader/internal/repository"
	"pdf-reader/internal/service"
	"pdf-reader/internal/storage"

	"github.com/clerk/clerk-sdk-go/v2"
)

func App() {
	// Configurar clerk
	clerk.SetKey(os.Getenv("CLERK_SECRET_KEY"))

	// Configurar DB
	pool, err := storage.NewDbPool(context.Background())

	if err != nil {
		log.Fatalf("Error conectando a la base de datos: %v", err)
	}

	defer pool.Close()

	// Configurar Storage

	// Inicializar repositorios
	// Configurar servicios
	bookRepo := repository.NewBookRepository(pool)
	userBookRepo := repository.NewUserBookRepository(pool)
	bookService := service.NewBookService(bookRepo)
	userBookService := service.NewUserBookService(userBookRepo)
	bookHandler := handler.NewBookHandler(bookService)
	userBookHandler := handler.NewUserBookHandler(userBookService)

	// configurar rutas
	mux := http.NewServeMux()

	// CRUD y funcionalidad del user book
	mux.Handle("GET /api/user-books", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))
	mux.Handle("GET /api/user-books/{id}", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))
	mux.Handle("POST /api/user-books", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))
	mux.Handle("DELETE /api/user-books/{id}", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))
	mux.Handle("GET /api/user-books/{id}/progress", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))
	mux.Handle("GET /api/user-books/{id}/favorite", auth.AuthenticateHandler(userBookHandler.GetUserBookHandler))

	// CRUD de los book
	mux.Handle("GET /api/books", auth.AuthenticateHandler(bookHandler.GetBooks))         // Get all books files
	mux.Handle("GET /api/books/{id}", auth.AuthenticateHandler(bookHandler.GetBooks))    // Get book file by book_id
	mux.Handle("POST /api/books", auth.AuthenticateHandler(bookHandler.GetBooks))        // Add book file to storage
	mux.Handle("DELETE /api/books/{id}", auth.AuthenticateHandler(bookHandler.GetBooks)) // Delete book file by book_id

	// Levantar servidor
	log.Fatal(http.ListenAndServe(":8080", mux))
}
