package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"task-manager/internal/model"

	"github.com/jackc/pgx/v5"
)

var ErrTaskNotFound = errors.New("no rows deleted")

var ErrNothingToUpdate = errors.New("nothing to update")

type TaskPatch struct {
	Title       *string
	Description *string
	Status      *string
}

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

func CreateTask(db *pgx.Conn, userID int, title string) (taskID int, err error) {
	query := `INSERT INTO tasks (user_id, title) VALUES ($1, $2) RETURNING id`
	err = db.QueryRow(context.Background(), query, userID, title).Scan(&taskID)
	if err != nil {
		return 0, err
	}
	return taskID, nil
}

func GetTaskByUserID(db *pgx.Conn, userID int) ([]model.Task, error) {
	var tasks []model.Task
	query := `SELECT id, title, status FROM tasks WHERE user_id = $1 ORDER BY id DESC`
	rows, err := db.Query(context.Background(), query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var t model.Task
		err := rows.Scan(&t.ID, &t.Title, &t.Status)
		if err != nil {
			return nil, err
		}
		t.UserID = userID
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func GetTaskByID(db *pgx.Conn, taskID, userID int) (model.Task, error) {
	var t model.Task
	query := `
		SELECT id, user_id, title, COALESCE(description, ''), status, created_at, updated_at
		FROM tasks
		WHERE id = $1 AND user_id = $2`
	err := db.QueryRow(context.Background(), query, taskID, userID).Scan(
		&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return t, err
	}
	return t, nil
}

func DeleteTask(db *pgx.Conn, taskID, userID int) error {
	query := `
	DELETE FROM tasks
	WHERE id = $1 AND user_id = $2`

	ct, err := db.Exec(context.Background(), query, taskID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func UpdateTask(db *pgx.Conn, taskID, userID int, patch TaskPatch) (model.Task, error) {
	var parts []string
	var args []interface{}
	n := 1

	if patch.Title != nil {
		parts = append(parts, fmt.Sprintf("title = $%d", n))
		args = append(args, *patch.Title)
		n++
	}
	if patch.Description != nil {
		parts = append(parts, fmt.Sprintf("description = $%d", n))
		args = append(args, *patch.Description)
		n++
	}
	if patch.Status != nil {
		parts = append(parts, fmt.Sprintf("status = $%d", n))
		args = append(args, *patch.Status)
		n++
	}
	if len(parts) == 0 {
		return model.Task{}, ErrNothingToUpdate
	}

	parts = append(parts, "updated_at = CURRENT_TIMESTAMP")

	args = append(args, taskID, userID)

	query := fmt.Sprintf(`
		UPDATE tasks
		SET %s
		WHERE id = $%d AND user_id = $%d
		RETURNING id, user_id, title, COALESCE(description, ''), status, created_at, updated_at`,
		strings.Join(parts, ", "),
		n,
		n+1,
	)

	var t model.Task
	err := db.QueryRow(context.Background(), query, args...).Scan(
		&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Task{}, ErrTaskNotFound
		}
		return model.Task{}, err
	}
	return t, nil
}
