package repository

import (
	"context"
	"task-manager/internal/model"

	"github.com/jackc/pgx/v5"
)

func CreateUser(db *pgx.Conn, user model.User) error {

	email := user.Email
	passwordHash := user.PasswordHash

	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2)`
	_, err := db.Exec(context.Background(), query, email, passwordHash)
	if err != nil {
		return err
	}
	return nil
}
