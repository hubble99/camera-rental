package usecase

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/helper"

	"golang.org/x/crypto/bcrypt"
)

// tokenTTL: lama token berlaku sejak login
const tokenTTL = 24 * time.Hour

type userUsecase struct {
	userRepo    domain.UserRepository
	emailSender domain.EmailSender // pihak ketiga (Gmail)
	jwtSecret   string
}

func NewUserUsecase(userRepo domain.UserRepository, emailSender domain.EmailSender, jwtSecret string) domain.UserUsecase {
	return &userUsecase{userRepo: userRepo, emailSender: emailSender, jwtSecret: jwtSecret}
}

// Register merapikan input, meng-hash password, menyimpan user,
// lalu mengirim email notifikasi di background.
func (u *userUsecase) Register(ctx context.Context, req domain.RegisterRequest) (domain.UserResponse, error) {
	// binding "required" meloloskan "   ", jadi dicek lagi setelah di-trim
	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		return domain.UserResponse{}, domain.ErrNameRequired
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.UserResponse{}, fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		Email:    normalizeEmail(req.Email),
		Password: string(hash),
		FullName: fullName,
	}

	if err := u.userRepo.Create(ctx, &user); err != nil {
		return domain.UserResponse{}, err
	}

	// Kirim email di goroutine (background):
	// - response register tidak perlu menunggu Gmail (bisa beberapa detik)
	// - kalau email gagal, register tetap sukses karena user sudah tersimpan
	go u.sendRegisterNotification(user.Email, user.FullName)

	return toUserResponse(user), nil
}

func (u *userUsecase) sendRegisterNotification(to, fullName string) {
	if err := u.emailSender.SendRegisterNotification(to, fullName); err != nil {
		log.Printf("register notification: %v", err)
		return
	}
	log.Printf("register notification terkirim ke %s", to)
}

// Login mencocokkan email + password, lalu membuat token JWT.
func (u *userUsecase) Login(ctx context.Context, req domain.LoginRequest) (domain.LoginResponse, error) {
	user, err := u.userRepo.FindByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		// Email tidak ada → balas pesan yang SAMA dengan password salah,
		// supaya orang tidak bisa menebak email mana yang terdaftar.
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.LoginResponse{}, domain.ErrInvalidCredentials
		}
		return domain.LoginResponse{}, err
	}

	// bandingkan password input dengan hash di DB (tidak pernah decrypt hash)
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return domain.LoginResponse{}, domain.ErrInvalidCredentials
	}

	token, err := helper.GenerateToken(user.ID, user.Email, user.Role, u.jwtSecret, tokenTTL)
	if err != nil {
		return domain.LoginResponse{}, fmt.Errorf("generate token: %w", err)
	}

	return domain.LoginResponse{Token: token}, nil
}

func (u *userUsecase) GetProfile(ctx context.Context, userID int) (domain.UserResponse, error) {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return domain.UserResponse{}, err
	}

	return toUserResponse(*user), nil
}

// UpdateProfile mengganti nama, dan password kalau diisi.
func (u *userUsecase) UpdateProfile(ctx context.Context, userID int, req domain.UpdateProfileRequest) (domain.UserResponse, error) {
	fullName := strings.TrimSpace(req.FullName)
	if fullName == "" {
		return domain.UserResponse{}, domain.ErrNameRequired
	}

	// ambil data lama dulu: perlu password lama kalau password tidak diganti
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return domain.UserResponse{}, err
	}

	user.FullName = fullName

	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return domain.UserResponse{}, fmt.Errorf("hash password: %w", err)
		}
		user.Password = string(hash)
	}

	if err := u.userRepo.UpdateProfile(ctx, user); err != nil {
		return domain.UserResponse{}, err
	}

	return toUserResponse(*user), nil
}

// TopUp menambah saldo wallet (simulasi: langsung masuk tanpa payment gateway).
func (u *userUsecase) TopUp(ctx context.Context, userID int, req domain.TopUpRequest) (domain.UserResponse, error) {
	// binding di handler sudah mengecek gt=0, tapi usecase tetap menjaga aturannya
	// sendiri supaya aman kalau dipanggil dari tempat lain (dan bisa di-unit test).
	if req.Amount <= 0 {
		return domain.UserResponse{}, domain.ErrInvalidAmount
	}

	user, err := u.userRepo.AddWallet(ctx, userID, req.Amount)
	if err != nil {
		return domain.UserResponse{}, err
	}

	return toUserResponse(*user), nil
}

// DeleteAccount menghapus akun milik user yang sedang login.
// Admin tidak boleh menghapus akunnya sendiri (hanya ada satu admin).
// User yang sudah punya histori booking ditolak oleh DB (lihat repository Delete).
func (u *userUsecase) DeleteAccount(ctx context.Context, userID int) error {
	user, err := u.userRepo.FindByID(ctx, userID)
	if err != nil {
		return err
	}

	if user.Role == domain.RoleAdmin {
		return domain.ErrAdminCannotDelete
	}

	return u.userRepo.Delete(ctx, userID)
}
