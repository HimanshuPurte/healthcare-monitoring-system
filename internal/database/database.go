package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var DB *pgxpool.Pool

func InitDB() error {

	if err := godotenv.Load(); err != nil {
		log.Println("Info: .env file not found, proceeding with system environment variables.")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return fmt.Errorf("FATAL: 'DATABASE_URL' environment variable not set")
	}

	var err error
	DB, err = pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		return fmt.Errorf("unable to create connection pool: %w", err)
	}

	if err = DB.Ping(context.Background()); err != nil {
		DB.Close()
		return fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Database connection successful.")
	create := `
	CREATE TABLE IF NOT EXISTS users(
		id SERIAL PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		created_at TIMESTAMPTZ DEFAULT NOW()
	);
	`
	_, err = DB.Exec(context.Background(), create)
	if err != nil {
		return fmt.Errorf("error creating tables: %w", err)
	}
	log.Println("Tables created successfully.")

	return nil
}
