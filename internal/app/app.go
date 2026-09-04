package app

import (
	"context"
	"fmt"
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
	storage, err := storage.NewStorageClient(context.TODO(), os.Getenv("S3_BUCKET"))

	if err != nil {
		fmt.Println(err)
		return
	}
	// Inicializar repositorios
	// Configurar servicios
	bookRepo := repository.NewBookRepository(pool)
	userBookRepo := repository.NewUserBookRepository(pool)
	bookService := service.NewBookService(bookRepo, userBookRepo, *storage)
	bookHandler := handler.NewBookHandler(bookService)

	// configurar rutas
	mux := http.NewServeMux()

	// CRUD de los book
	mux.Handle("GET /api/books", auth.AuthenticateHandler(bookHandler.GetBooks))           // Get all books files
	mux.Handle("GET /api/books/{id}", auth.AuthenticateHandler(bookHandler.GetBookById))   // Get book file by book_id
	mux.Handle("POST /api/books", auth.AuthenticateHandler(bookHandler.AddBook))           // Add book file to storage
	mux.Handle("DELETE /api/books/{id}", auth.AuthenticateHandler(bookHandler.DeleteBook)) // Delete user book by book_id

	// Levantar servidor
	log.Fatal(http.ListenAndServe(":8080", mux))
}
