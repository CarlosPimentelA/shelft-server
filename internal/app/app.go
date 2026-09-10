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
	userRepo := repository.NewRepository(pool)
	bookService := service.NewBookService(bookRepo, userBookRepo, *storage, *userRepo)
	userService := service.NewService(userRepo)
	bookHandler := handler.NewBookHandler(bookService)

	// configurar rutas
	mux := http.NewServeMux()

	mux.Handle("GET /api/books", auth.AuthenticateHandler(userService, bookHandler.GetBooks))
	mux.Handle("GET /api/books/{id}", auth.AuthenticateHandler(userService, bookHandler.GetBookById))
	mux.Handle("POST /api/books", auth.AuthenticateHandler(userService, bookHandler.AddBook))
	mux.Handle("DELETE /api/books/{id}", auth.AuthenticateHandler(userService, bookHandler.DeleteBook))
	mux.Handle("PATCH /api/books/{id}/favorites", auth.AuthenticateHandler(userService, bookHandler.ToggleFavorites))
	mux.Handle("PATCH /api/books/{id}/progress", auth.AuthenticateHandler(userService, bookHandler.UpdateProgress))

	// Levantar servidor
	log.Fatal(http.ListenAndServe(":8080", auth.WithCORS(mux)))
}
