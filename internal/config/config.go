package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

// LoadEnv membaca file .env (cukup dipanggil sekali di awal main).
// Error diabaikan supaya tetap jalan kalau env di-set langsung dari OS/deploy.
func LoadEnv() {
	_ = godotenv.Load()
}

// GetEnv mengambil env wajib; program berhenti kalau kosong.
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

// GetEnvInt mengambil env angka yang OPSIONAL. Kalau kosong atau bukan angka positif,
// pakai nilai default (beda dengan GetEnv yang menghentikan program).
func GetEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	n, err := strconv.Atoi(value)
	if err != nil || n <= 0 {
		log.Printf("env %s=%q tidak valid, pakai default %d", key, value, defaultValue)
		return defaultValue
	}
	return n
}
