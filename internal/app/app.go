package app

import (
	"context"
	"log"
	"net/http"
	"os"
	"pdf-reader/internal/auth"
	"pdf-reader/internal/handlers/books"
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

	// Configurar middlewares

	// Configurar validator

	// configurar rutas
	mux := http.NewServeMux()

	mux.Handle("GET /api/books", auth.AuthenticateHandler(books.GetBooks))

	mux.Handle("GET /api/books/{id}", auth.AuthenticateHandler(books.GetBookById))

	mux.Handle("POST /api/books", auth.AuthenticateHandler(books.AddBook))

	mux.Handle("DELETE /api/books/{id}", auth.AuthenticateHandler(books.DeleteBook))

	mux.Handle("GET /api/books/{id}/progress", auth.AuthenticateHandler(books.UpdateProgressFromBook))

	mux.Handle("GET /api/books/{id}/favorite", auth.AuthenticateHandler(books.ChangeToFavoriteBook))

	mux.Handle("GET /api/search", auth.AuthenticateHandler(books.SearchBook))

	// Levantar servidor
	log.Fatal(http.ListenAndServe(":8080", mux))
}
