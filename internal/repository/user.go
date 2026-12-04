package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"camera-rental/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

// Create menyimpan user baru. role dan wallet tidak di-insert, jadi memakai
// DEFAULT dari DB ('user' dan 0). Nilainya diambil balik lewat RETURNING
// supaya struct user terisi lengkap tanpa query tambahan.
func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (email, password, full_name)
		VALUES ($1, $2, $3)
		RETURNING id, role, wallet`

	err := r.db.QueryRowContext(ctx, query,
		user.Email, user.Password, user.FullName,
	).Scan(&user.ID, &user.Role, &user.Wallet)
	if err != nil {
		// email UNIQUE di DB → kalau bentrok, ubah jadi error domain (nanti jadi 409)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
			return domain.ErrEmailExists
		}
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

// FindByEmail mengambil satu user berdasarkan email (dipakai saat login).
func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, email, password, full_name, role, wallet
		FROM users
		WHERE email = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Password, &u.FullName, &u.Role, &u.Wallet,
	)
	// sql.ErrNoRows = query tidak menemukan baris → ubah jadi error domain
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &u, nil
}

func (r *userRepository) FindByID(ctx context.Context, id int) (*domain.User, error) {
	query := `
		SELECT id, email, password, full_name, role, wallet
		FROM users
		WHERE id = $1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID, &u.Email, &u.Password, &u.FullName, &u.Role, &u.Wallet,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	return &u, nil
}

// UpdateProfile menyimpan full_name dan password (sudah di-hash oleh usecase).
func (r *userRepository) UpdateProfile(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users
		SET full_name = $1, password = $2
		WHERE id = $3`

	res, err := r.db.ExecContext(ctx, query, user.FullName, user.Password, user.ID)
	if err != nil {
		return fmt.Errorf("update user profile: %w", err)
	}

	return checkAffected(res, domain.ErrUserNotFound)
}

// AddWallet menambah saldo secara atomik dan mengembalikan data user terbaru.
//
// "wallet = wallet + $1" dihitung oleh database dalam satu perintah.
// Jangan "SELECT wallet → tambah di Go → UPDATE wallet = hasil": kalau ada dua
// top up bersamaan, keduanya membaca saldo lama yang sama dan salah satu tambahan hilang.
func (r *userRepository) AddWallet(ctx context.Context, userID int, amount float64) (*domain.User, error) {
	query := `
		UPDATE users
		SET wallet = wallet + $1
		WHERE id = $2
		RETURNING id, email, password, full_name, role, wallet`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, amount, userID).Scan(
		&u.ID, &u.Email, &u.Password, &u.FullName, &u.Role, &u.Wallet,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("add wallet: %w", err)
	}

	return &u, nil
}

// CountByRole menghitung jumlah user dengan role tertentu (dipakai laporan admin).
func (r *userRepository) CountByRole(ctx context.Context, role string) (int, error) {
	var total int
	err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = $1`, role).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return total, nil
}

// Delete menghapus user. Tidak perlu mengecek "punya booking atau tidak" dengan
// query terpisah: FOREIGN KEY bookings.user_id (ON DELETE RESTRICT) membuat DB
// menolak DELETE kalau masih ada booking. Cara ini juga aman dari race condition,
// karena tidak ada jeda antara "cek" dan "hapus" yang bisa diselipi booking baru.
func (r *userRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == foreignKeyViolation {
			return domain.ErrUserHasBookings
		}
		return fmt.Errorf("delete user: %w", err)
	}

	return checkAffected(res, domain.ErrUserNotFound)
}
