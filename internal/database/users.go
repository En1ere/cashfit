package database

import (
	"context"
	"database/sql"
	"log"

	"github.com/En1ere/cashfit-go/internal/models"
)

type UsersRepo struct {
	db *sql.DB
}

func NewUsersRepo(db *sql.DB) *UsersRepo {
	return &UsersRepo{db: db}
}

func (r *UsersRepo) GetAll(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT user_id, username, name, email, avatar_url, birthdate, last_name FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.Name, &user.Email, &user.AvatarUrl, &user.Birthdate, &user.LastName); err != nil {
			log.Printf("scan error: %v", err)
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *UsersRepo) GetAllWithoutContext() ([]models.User, error) {
	return r.GetAll(context.Background())
}
