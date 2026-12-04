package domain

import (
	"context"
	"errors"
	"time"
)

// Nilai kolom payments. Harus sama dengan CHECK di ddl.sql.
const (
	PaymentMethodWallet   = "wallet"
	PaymentMethodTransfer = "transfer" // simulasi payment gateway yang selalu sukses
	PaymentStatusPaid     = "paid"
)

// ========== Entity ==========

type Payment struct {
	ID        int
	BookingID int
	Amount    float64
	Method    string
	Status    string
	PaidAt    time.Time
}

// ========== Error ==========

var ErrInvalidPaymentMethod = errors.New("payment_method harus wallet atau transfer")

// ========== Request & Response ==========

// PayRequest: body JSON untuk POST /bookings/:id/pay.
// Status pembayaran TIDAK dikirim client: selalu ditentukan server.
type PayRequest struct {
	PaymentMethod string `json:"payment_method" binding:"required,oneof=wallet transfer" example:"wallet"`
}

type PaymentResponse struct {
	ID            int     `json:"id" example:"1"`
	BookingID     int     `json:"booking_id" example:"1"`
	BookingCode   string  `json:"booking_code" example:"BK20261204-A1B2C3"`
	Amount        float64 `json:"amount" example:"750000"`
	PaymentMethod string  `json:"payment_method" example:"wallet"`
	PaymentStatus string  `json:"payment_status" example:"paid"`
	PaidAt        string  `json:"paid_at" example:"2026-12-04 17:05:00"`
}

// ========== Interface ==========

// PaymentRepository membungkus proses bayar dalam satu transaction database.
//
// WithTx menjalankan fn di dalam transaction:
//   - fn return nil   → COMMIT (semua perubahan disimpan)
//   - fn return error → ROLLBACK (semua perubahan dibatalkan)
//
// Aturan bisnis (sudah dibayar? expired? saldo cukup?) ditulis di usecase,
// repository hanya menyediakan langkah-langkah query lewat PaymentTx.
type PaymentRepository interface {
	WithTx(ctx context.Context, fn func(tx PaymentTx) error) error
	TotalRevenue(ctx context.Context) (total float64, count int, err error)
}

// PaymentTx: query-query yang dijalankan DI DALAM transaction pembayaran.
// Method "Lock..." memakai SELECT ... FOR UPDATE: baris dikunci sampai transaction
// selesai, sehingga request lain yang menyentuh baris yang sama harus menunggu.
type PaymentTx interface {
	LockBooking(ctx context.Context, bookingID, userID int) (*Booking, error)
	LockProduct(ctx context.Context, productID int) (*Product, error)
	LockWallet(ctx context.Context, userID int) (float64, error)
	DeductWallet(ctx context.Context, userID int, amount float64) error
	CreatePayment(ctx context.Context, payment *Payment) error
	UpdateBookingStatus(ctx context.Context, bookingID int, status string) error
	UpdateProductStatus(ctx context.Context, productID int, status bool) error
}

type PaymentUsecase interface {
	Pay(ctx context.Context, userID, bookingID int, req PayRequest) (PaymentResponse, error)
}
