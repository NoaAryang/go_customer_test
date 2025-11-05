package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
)

func InitDB() *sql.DB {
	db, err := RetryablePostgres(10, 3*time.Second) // max 10, delay 3s
	if err != nil {
		log.Fatal("DB unreachable:", err)
	}
	return db
}

// RetryablePostgres connects to PostgreSQL with retry mechanism
func RetryablePostgres(maxRetries int, delay time.Duration) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	var db *sql.DB
	var err error

	for i := 1; i <= maxRetries; i++ {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			log.Printf("Failed to open DB (attempt %d/%d): %v", i, maxRetries, err)
			time.Sleep(delay)
			continue
		}

		err = db.Ping()
		if err == nil {
			log.Println("Connected to PostgreSQL")
			return db, nil
		}

		log.Printf("PostgreSQL ping failed (attempt %d/%d): %v", i, maxRetries, err)
		db.Close()
		time.Sleep(delay)
	}

	return nil, fmt.Errorf("PostgreSQL failed after %d attempts: %w", maxRetries, err)
}
