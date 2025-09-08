package server

import (
	"context"
	"log"
	"os"

	"github.com/joho/godotenv"

	"finapp-backend/internal/db"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No.env file found")
	}

	ctx := context.Background()

	conn, err := db.Connect(ctx)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}
	defer conn.Close(ctx)
}
