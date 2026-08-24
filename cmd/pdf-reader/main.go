package main

import (
	"pdf-reader/internal/app"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	app.App()
}
