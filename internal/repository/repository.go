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

func GetUserByEmail(db *pgx.Conn, email string) (model.User, error) {
	var user model.User
	query := `SELECT id, email, password_hash, created_at FROM users WHERE email = $1`
	err := db.QueryRow(context.Background(), query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return user, err
	}
	return user, nil
}
