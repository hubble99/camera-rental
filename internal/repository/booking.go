package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"camera-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

type bookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) domain.BookingRepository {
	return &bookingRepository{db: db}
}

// Create menyimpan booking baru dengan status pending (DEFAULT di DB).
//
// expires_at dihitung oleh DB (NOW() + x menit), bukan oleh Go, supaya
// sama-sama memakai jam database dengan pengecekan "expires_at < NOW()" saat bayar.
func (r *bookingRepository) Create(ctx context.Context, b *domain.Booking, expiryMinutes int) error {
	query := `
		INSERT INTO bookings (user_id, product_id, booking_code, start_date, end_date, total_price, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW() + make_interval(mins => $7::int))
		RETURNING id, booking_status, expires_at, created_at`

	err := r.db.QueryRowContext(ctx, query,
		b.UserID, b.ProductID, b.BookingCode, b.StartDate, b.EndDate, b.TotalPrice, expiryMinutes,
	).Scan(&b.ID, &b.Status, &b.ExpiresAt, &b.CreatedAt)
	if err != nil {
		// Produk sudah dicek ada di usecase, jadi FK yang gagal di sini adalah user_id:
		// akun sudah dihapus tapi tokennya masih dipakai (JWT tetap valid sampai kedaluwarsa).
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
			return domain.ErrUserNotFound
		}
		return fmt.Errorf("insert booking: %w", err)
	}

	return nil
}

// FindByUserID mengambil semua booking milik satu user, terbaru di atas.
// JOIN ke products untuk mengambil nama produk.
func (r *bookingRepository) FindByUserID(ctx context.Context, userID int) ([]domain.Booking, error) {
	query := `
		SELECT b.id, b.user_id, b.product_id, p.name, b.booking_code, b.start_date, b.end_date,
		       b.total_price, b.booking_status, b.expires_at, b.created_at
		FROM bookings b
		JOIN products p ON p.id = b.product_id
		WHERE b.user_id = $1
		ORDER BY b.created_at DESC, b.id DESC`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("find bookings by user: %w", err)
	}
	defer rows.Close()

	bookings := make([]domain.Booking, 0)
	for rows.Next() {
		var b domain.Booking
		if err := rows.Scan(
			&b.ID, &b.UserID, &b.ProductID, &b.ProductName, &b.BookingCode, &b.StartDate, &b.EndDate,
			&b.TotalPrice, &b.Status, &b.ExpiresAt, &b.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bookings: %w", err)
	}

	return bookings, nil
}
