package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"camera-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

type paymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) domain.PaymentRepository {
	return &paymentRepository{db: db}
}

// WithTx membuka transaction, menjalankan fn, lalu COMMIT kalau fn sukses.
// Kalau fn mengembalikan error, defer Rollback membatalkan semua perubahan.
func (r *paymentRepository) WithTx(ctx context.Context, fn func(tx domain.PaymentTx) error) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	// Aman dipanggil walau sudah Commit: Rollback setelah Commit tidak melakukan apa-apa.
	defer tx.Rollback()

	if err := fn(&paymentTx{tx: tx}); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// TotalRevenue menjumlahkan semua payment yang statusnya paid.
// COALESCE: kalau belum ada payment, SUM menghasilkan NULL → diganti 0.
func (r *paymentRepository) TotalRevenue(ctx context.Context) (float64, int, error) {
	query := `
		SELECT COALESCE(SUM(amount), 0), COUNT(*)
		FROM payments
		WHERE payment_status = $1`

	var total float64
	var count int
	if err := r.db.QueryRowContext(ctx, query, domain.PaymentStatusPaid).Scan(&total, &count); err != nil {
		return 0, 0, fmt.Errorf("total revenue: %w", err)
	}
	return total, count, nil
}

// ========== Query di dalam transaction ==========

// paymentTx memakai *sql.Tx (bukan *sql.DB), jadi semua query-nya
// ikut transaction yang sama dan ikut di-commit / di-rollback bersama.
type paymentTx struct {
	tx *sql.Tx
}

// LockBooking mengambil booking milik user dan menguncinya (FOR UPDATE).
// Kalau ada request bayar kedua untuk booking yang sama, request itu menunggu
// di sini sampai transaction pertama selesai, lalu membaca status yang sudah "paid".
// "user_id = $2" memastikan user tidak bisa membayar booking orang lain.
func (t *paymentTx) LockBooking(ctx context.Context, bookingID, userID int) (*domain.Booking, error) {
	query := `
		SELECT id, user_id, product_id, booking_code, start_date, end_date,
		       total_price, booking_status, expires_at, created_at,
		       expires_at < NOW() AS is_expired
		FROM bookings
		WHERE id = $1 AND user_id = $2
		FOR UPDATE`

	var b domain.Booking
	err := t.tx.QueryRowContext(ctx, query, bookingID, userID).Scan(
		&b.ID, &b.UserID, &b.ProductID, &b.BookingCode, &b.StartDate, &b.EndDate,
		&b.TotalPrice, &b.Status, &b.ExpiresAt, &b.CreatedAt, &b.IsExpired,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrBookingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock booking: %w", err)
	}
	return &b, nil
}

// LockProduct mengunci baris produk. Dua user yang membayar kamera yang sama
// bersamaan akan antre di sini; yang kedua membaca status false lalu ditolak.
func (t *paymentTx) LockProduct(ctx context.Context, productID int) (*domain.Product, error) {
	query := `
		SELECT id, name, COALESCE(package, ''), rate, status, COALESCE(description, '')
		FROM products
		WHERE id = $1
		FOR UPDATE`

	var p domain.Product
	err := t.tx.QueryRowContext(ctx, query, productID).Scan(
		&p.ID, &p.Name, &p.Package, &p.Rate, &p.Status, &p.Description,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock product: %w", err)
	}
	return &p, nil
}

// LockWallet mengunci baris user dan mengembalikan saldo saat ini.
func (t *paymentTx) LockWallet(ctx context.Context, userID int) (float64, error) {
	var wallet float64
	err := t.tx.QueryRowContext(ctx, `SELECT wallet FROM users WHERE id = $1 FOR UPDATE`, userID).Scan(&wallet)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrUserNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("lock wallet: %w", err)
	}
	return wallet, nil
}

// DeductWallet mengurangi saldo. CHECK (wallet >= 0) di DB jadi jaring pengaman
// terakhir kalau sampai ada bug yang membuat saldo minus.
func (t *paymentTx) DeductWallet(ctx context.Context, userID int, amount float64) error {
	res, err := t.tx.ExecContext(ctx, `UPDATE users SET wallet = wallet - $1 WHERE id = $2`, amount, userID)
	if err != nil {
		return fmt.Errorf("deduct wallet: %w", err)
	}
	return checkAffected(res, domain.ErrUserNotFound)
}

// CreatePayment menyimpan payment. booking_id UNIQUE di DB: kalau entah bagaimana
// ada payment kedua untuk booking yang sama, DB menolaknya → ErrBookingAlreadyPaid.
func (t *paymentTx) CreatePayment(ctx context.Context, p *domain.Payment) error {
	query := `
		INSERT INTO payments (booking_id, amount, payment_method, payment_status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, paid_at`

	err := t.tx.QueryRowContext(ctx, query, p.BookingID, p.Amount, p.Method, p.Status).Scan(&p.ID, &p.PaidAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.ErrBookingAlreadyPaid
		}
		return fmt.Errorf("insert payment: %w", err)
	}
	return nil
}

func (t *paymentTx) UpdateBookingStatus(ctx context.Context, bookingID int, status string) error {
	res, err := t.tx.ExecContext(ctx, `UPDATE bookings SET booking_status = $1 WHERE id = $2`, status, bookingID)
	if err != nil {
		return fmt.Errorf("update booking status: %w", err)
	}
	return checkAffected(res, domain.ErrBookingNotFound)
}

func (t *paymentTx) UpdateProductStatus(ctx context.Context, productID int, status bool) error {
	res, err := t.tx.ExecContext(ctx, `UPDATE products SET status = $1 WHERE id = $2`, status, productID)
	if err != nil {
		return fmt.Errorf("update product status: %w", err)
	}
	return checkAffected(res, domain.ErrProductNotFound)
}
