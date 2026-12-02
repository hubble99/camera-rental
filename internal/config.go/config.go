package config

import (
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"log"
	"os"
)

// load env
func LoadEnv() {
	_ = godotenv.Load()
}

// ambil nilai2 dari env
func GetEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("env %s belum diisi", key)
	}
	return value
}

func InitDB() *sql.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s connect_timeout=5",
		GetEnv("DB_HOST"),
		GetEnv("DB_PORT"),
		GetEnv("DB_USER"),
		GetEnv("DB_PASSWORD"),
		GetEnv("DB_NAME"),
		GetEnv("DB_SSLMODE"),
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}

	return db
}

func LoadJWTSecret() (string, error) {
	_ = godotenv.Load()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return "", errors.New("env JWT_SECRET belum diisi")
	}

	return secret, nil
}
