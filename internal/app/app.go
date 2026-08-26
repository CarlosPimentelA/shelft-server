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
	repo := repository.NewBookRepository(pool)
	svc := service.NewBookService(repo)
	h := handler.NewBookHandler(svc)

	// configurar rutas
	mux := http.NewServeMux()

	mux.Handle("GET /api/books", auth.AuthenticateHandler(h.GetBooks))
	mux.Handle("GET /api/books/{id}", auth.AuthenticateHandler(h.GetBooks))
	mux.Handle("POST /api/books", auth.AuthenticateHandler(h.GetBooks))
	mux.Handle("DELETE /api/books/{id}", auth.AuthenticateHandler(h.GetBooks))
	mux.Handle("GET /api/books/{id}/progress", auth.AuthenticateHandler(h.GetBooks))
	mux.Handle("GET /api/books/{id}/favorite", auth.AuthenticateHandler(h.GetBooks))

	// Levantar servidor
	log.Fatal(http.ListenAndServe(":8080", mux))
}
