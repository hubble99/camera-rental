package domain

import (
	"context"
	"errors"
	"time"
)

// Nilai kolom bookings.booking_status. Harus sama dengan CHECK di ddl.sql.
const (
	BookingStatusPending = "pending"
	BookingStatusPaid    = "paid"
	BookingStatusExpired = "expired"
)

// ========== Entity ==========

// Booking mencerminkan satu baris di tabel bookings.
type Booking struct {
	ID          int
	UserID      int
	ProductID   int
	ProductName string // bukan kolom bookings: hasil JOIN ke products
	BookingCode string
	StartDate   time.Time
	EndDate     time.Time
	TotalPrice  float64
	Status      string
	ExpiresAt   time.Time
	CreatedAt   time.Time
	IsExpired   bool // bukan kolom: dihitung DB (expires_at < NOW()) saat proses bayar
}

// ========== Error ==========

var (
	ErrInvalidDateFormat   = errors.New("format tanggal harus YYYY-MM-DD")
	ErrStartDateInPast     = errors.New("start_date tidak boleh sebelum hari ini")
	ErrEndBeforeStart      = errors.New("end_date tidak boleh sebelum start_date")
	ErrBookingTooLong      = errors.New("lama sewa maksimal 30 hari")
	ErrBookingNotFound     = errors.New("booking tidak ditemukan")
	ErrBookingAlreadyPaid  = errors.New("booking sudah dibayar")
	ErrBookingExpired      = errors.New("booking sudah expired, silakan buat booking baru")
	ErrInsufficientBalance = errors.New("saldo wallet tidak cukup")
)

// ========== Request & Response ==========

// CreateBookingRequest: body JSON untuk POST /bookings.
// Tanggal dikirim sebagai string "YYYY-MM-DD" lalu di-parse di usecase,
// supaya pesan error format tanggal bisa dibuat jelas.
type CreateBookingRequest struct {
	ProductID int    `json:"product_id" binding:"required,gt=0" example:"1"`
	StartDate string `json:"start_date" binding:"required" example:"2026-12-10"`
	EndDate   string `json:"end_date" binding:"required" example:"2026-12-12"`
}

type BookingResponse struct {
	ID            int     `json:"id" example:"1"`
	BookingCode   string  `json:"booking_code" example:"BK20261204-A1B2C3"`
	ProductID     int     `json:"product_id" example:"1"`
	ProductName   string  `json:"product_name" example:"Sony A7 III"`
	StartDate     string  `json:"start_date" example:"2026-12-10"`
	EndDate       string  `json:"end_date" example:"2026-12-12"`
	TotalDays     int     `json:"total_days" example:"3"`
	TotalPrice    float64 `json:"total_price" example:"750000"`
	BookingStatus string  `json:"booking_status" example:"pending"`
	ExpiresAt     string  `json:"expires_at" example:"2026-12-04 17:30:00"`
	CreatedAt     string  `json:"created_at" example:"2026-12-04 17:00:00"`
}

// ========== Interface ==========

type BookingRepository interface {
	// Create menyimpan booking dan mengisi ID, Status, ExpiresAt, CreatedAt dari DB.
	Create(ctx context.Context, booking *Booking, expiryMinutes int) error
	FindByUserID(ctx context.Context, userID int) ([]Booking, error)
}

type BookingUsecase interface {
	Create(ctx context.Context, userID int, req CreateBookingRequest) (BookingResponse, error)
	GetMyBookings(ctx context.Context, userID int) ([]BookingResponse, error)
}
