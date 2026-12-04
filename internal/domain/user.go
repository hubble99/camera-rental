package domain

import (
	"context"
	"errors"
)

// ========== Entity ==========

// User mencerminkan satu baris di tabel users.
type User struct {
	ID       int
	Email    string
	Password string // sudah di-hash (bcrypt), tidak pernah dikirim ke client
	FullName string
	Role     string
	Wallet   float64
}

// ========== Error ==========

var (
	ErrNameRequired       = errors.New("nama tidak boleh kosong")
	ErrEmailExists        = errors.New("email sudah terdaftar")
	ErrUserNotFound       = errors.New("user tidak ditemukan")
	ErrInvalidCredentials = errors.New("email atau password salah")
	ErrInvalidAmount      = errors.New("nominal top up harus lebih dari 0")
	ErrUserHasBookings    = errors.New("akun tidak bisa dihapus karena sudah memiliki histori booking")
	ErrAdminCannotDelete  = errors.New("akun admin tidak bisa dihapus")
)

// ========== Request & Response ==========

// RegisterRequest: body JSON untuk POST /users/register.
// Tag `binding` divalidasi otomatis oleh Gin saat ShouldBindJSON.
// Tidak ada field role: semua yang daftar lewat API otomatis jadi "user" (default di DB).
type RegisterRequest struct {
	FullName string `json:"full_name" binding:"required,max=100" example:"Budi Santoso"`
	Email    string `json:"email" binding:"required,email,max=100" example:"budi@example.com"`
	// max=72 karena bcrypt hanya memakai 72 byte pertama password
	Password string `json:"password" binding:"required,min=8,max=72" example:"password123"`
}

// UserResponse: data user yang aman dikirim ke client (tanpa password).
type UserResponse struct {
	ID       int     `json:"id" example:"2"`
	Email    string  `json:"email" example:"budi@example.com"`
	FullName string  `json:"full_name" example:"Budi Santoso"`
	Role     string  `json:"role" example:"user"`
	Wallet   float64 `json:"wallet" example:"0"`
}

// LoginRequest: body JSON untuk POST /users/login.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"budi@example.com"`
	Password string `json:"password" binding:"required" example:"password123"`
}

// LoginResponse: token JWT yang dipakai di header Authorization untuk endpoint lain.
type LoginResponse struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}

// UpdateProfileRequest: body JSON untuk PUT /users/me.
// Email tidak bisa diubah karena dipakai untuk login.
// Password opsional: kosong / tidak dikirim = password lama tetap dipakai.
type UpdateProfileRequest struct {
	FullName string `json:"full_name" binding:"required,max=100" example:"Budi Santoso Baru"`
	Password string `json:"password" binding:"omitempty,min=8,max=72" example:"passwordbaru123"`
}

// TopUpRequest: body JSON untuk POST /users/topup (wallet simulasi, tanpa payment gateway).
// lte=10000000 → maksimal Rp10 juta sekali top up, supaya angka absurd ditolak.
type TopUpRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0,lte=10000000" example:"500000"`
}

// ========== Interface ==========

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id int) (*User, error)
	UpdateProfile(ctx context.Context, user *User) error
	AddWallet(ctx context.Context, userID int, amount float64) (*User, error)
	CountByRole(ctx context.Context, role string) (int, error)
	Delete(ctx context.Context, id int) error
}

type UserUsecase interface {
	Register(ctx context.Context, req RegisterRequest) (UserResponse, error)
	Login(ctx context.Context, req LoginRequest) (LoginResponse, error)
	GetProfile(ctx context.Context, userID int) (UserResponse, error)
	UpdateProfile(ctx context.Context, userID int, req UpdateProfileRequest) (UserResponse, error)
	TopUp(ctx context.Context, userID int, req TopUpRequest) (UserResponse, error)
	DeleteAccount(ctx context.Context, userID int) error
}

// EmailSender: pengirim email (pihak ketiga: Gmail SMTP).
// Dibuat interface supaya usecase tidak tergantung langsung pada Gmail.
type EmailSender interface {
	SendRegisterNotification(to, fullName string) error
}
