package storage

import (
	"context"
	"fmt"
	"task-manager/internal/config"

	"github.com/jackc/pgx/v5"
)

func ConnectToDB(cfg config.Config) (*pgx.Conn, error) {

	host := cfg.DBHost
	dbPort := cfg.DBPort
	dbUser := cfg.DBUser
	dbPassword := cfg.DBPassword
	dbName := cfg.DBName
	dbSSLMode := cfg.DBSSLMode

	urlConnection := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser,
		dbPassword,
		host,
		dbPort,
		dbName,
		dbSSLMode,
	)

	conn, err := pgx.Connect(context.Background(), urlConnection)
	if err != nil {
		return nil, err
	}

	err = conn.Ping(context.Background())
	if err != nil {
		return nil, err
	}
	return conn, nil
}
