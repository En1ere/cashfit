package app

import (
	"fmt"
	"log"

	"github.com/En1ere/cashfit-go/internal/database"
	"github.com/joho/godotenv"
)

func Run() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No.env file found")
	}
	db, err := database.ConnectDb()
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}
	defer db.Close()

	usersRepo := database.NewUsersRepo(db)
	users, err := usersRepo.GetAllWithoutContext()

	fmt.Printf("=== users === %#v", users)

	fmt.Printf("\n_____________________________________\n")
	fmt.Println("Run initialization whole app")
}
