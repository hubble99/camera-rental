package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/helper"
	"camera-rental/internal/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

const testSecret = "test-secret"

var ctx = context.Background()

// hashPassword membuat hash bcrypt untuk test. MinCost supaya test cepat
// (DefaultCost sengaja lambat untuk keamanan, tidak perlu di test).
func hashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return string(hash)
}

// waitFor menunggu sinyal dari goroutine (email dikirim di background).
// Tanpa ini, test bisa selesai duluan sebelum goroutine sempat memanggil mock.
func waitFor(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("goroutine email tidak terpanggil dalam 1 detik")
	}
}

// ==================== Register (fitur pihak ketiga: email) ====================

func TestRegister(t *testing.T) {
	t.Run("sukses: input dirapikan, password di-hash, email notifikasi dikirim", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		mailer := new(mocks.EmailSender)

		// MatchedBy: argumen dicek dengan fungsi, bukan nilai persis
		// (hash bcrypt selalu berbeda, jadi dicek dengan CompareHashAndPassword).
		repo.On("Create", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
			return u.FullName == "Budi Santoso" &&
				u.Email == "budi@example.com" &&
				bcrypt.CompareHashAndPassword([]byte(u.Password), []byte("password123")) == nil
		})).Run(func(args mock.Arguments) {
			// meniru RETURNING id, role, wallet dari DB
			u := args.Get(1).(*domain.User)
			u.ID, u.Role, u.Wallet = 7, domain.RoleUser, 0
		}).Return(nil)

		sent := make(chan struct{})
		mailer.On("SendRegisterNotification", "budi@example.com", "Budi Santoso").
			Run(func(mock.Arguments) { close(sent) }).
			Return(nil)

		uc := NewUserUsecase(repo, mailer, testSecret)
		res, err := uc.Register(ctx, domain.RegisterRequest{
			FullName: "  Budi Santoso  ",
			Email:    "Budi@Example.COM",
			Password: "password123",
		})

		require.NoError(t, err)
		assert.Equal(t, domain.UserResponse{
			ID: 7, Email: "budi@example.com", FullName: "Budi Santoso", Role: domain.RoleUser, Wallet: 0,
		}, res)

		waitFor(t, sent)
		repo.AssertExpectations(t)
		mailer.AssertExpectations(t)
	})

	t.Run("email gagal terkirim: register tetap sukses", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		mailer := new(mocks.EmailSender)

		repo.On("Create", mock.Anything, mock.Anything).Run(func(args mock.Arguments) {
			args.Get(1).(*domain.User).ID = 8
		}).Return(nil)

		sent := make(chan struct{})
		mailer.On("SendRegisterNotification", mock.Anything, mock.Anything).
			Run(func(mock.Arguments) { close(sent) }).
			Return(errors.New("smtp: 535 username and password not accepted"))

		uc := NewUserUsecase(repo, mailer, testSecret)
		res, err := uc.Register(ctx, domain.RegisterRequest{FullName: "Budi", Email: "budi@example.com", Password: "password123"})

		require.NoError(t, err)
		assert.Equal(t, 8, res.ID)
		waitFor(t, sent)
	})

	t.Run("nama hanya spasi: ditolak, tidak menyimpan dan tidak mengirim email", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		mailer := new(mocks.EmailSender)

		uc := NewUserUsecase(repo, mailer, testSecret)
		_, err := uc.Register(ctx, domain.RegisterRequest{FullName: "   ", Email: "budi@example.com", Password: "password123"})

		assert.ErrorIs(t, err, domain.ErrNameRequired)
		repo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
		mailer.AssertNotCalled(t, "SendRegisterNotification", mock.Anything, mock.Anything)
	})

	t.Run("email sudah terdaftar: error diteruskan, email tidak dikirim", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		mailer := new(mocks.EmailSender)
		repo.On("Create", mock.Anything, mock.Anything).Return(domain.ErrEmailExists)

		uc := NewUserUsecase(repo, mailer, testSecret)
		_, err := uc.Register(ctx, domain.RegisterRequest{FullName: "Budi", Email: "budi@example.com", Password: "password123"})

		assert.ErrorIs(t, err, domain.ErrEmailExists)
		mailer.AssertNotCalled(t, "SendRegisterNotification", mock.Anything, mock.Anything)
	})
}

// ==================== Login ====================

func TestLogin(t *testing.T) {
	user := &domain.User{
		ID:       7,
		Email:    "budi@example.com",
		Password: hashPassword(t, "password123"),
		FullName: "Budi",
		Role:     domain.RoleUser,
	}

	t.Run("sukses: email dinormalisasi dan token berisi id + role", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByEmail", mock.Anything, "budi@example.com").Return(user, nil)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		res, err := uc.Login(ctx, domain.LoginRequest{Email: "  BUDI@example.com ", Password: "password123"})

		require.NoError(t, err)
		claims, err := helper.ParseToken(res.Token, testSecret)
		require.NoError(t, err)
		assert.Equal(t, 7, claims.UserID)
		assert.Equal(t, domain.RoleUser, claims.Role)
		repo.AssertExpectations(t)
	})

	t.Run("password salah", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByEmail", mock.Anything, "budi@example.com").Return(user, nil)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		_, err := uc.Login(ctx, domain.LoginRequest{Email: "budi@example.com", Password: "salah123"})

		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("email tidak terdaftar: pesan error SAMA dengan password salah", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByEmail", mock.Anything, "tidakada@example.com").Return(nil, domain.ErrUserNotFound)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		_, err := uc.Login(ctx, domain.LoginRequest{Email: "tidakada@example.com", Password: "password123"})

		assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
	})

	t.Run("database error: diteruskan apa adanya (bukan dianggap kredensial salah)", func(t *testing.T) {
		dbErr := errors.New("connection refused")
		repo := new(mocks.UserRepository)
		repo.On("FindByEmail", mock.Anything, "budi@example.com").Return(nil, dbErr)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		_, err := uc.Login(ctx, domain.LoginRequest{Email: "budi@example.com", Password: "password123"})

		assert.ErrorIs(t, err, dbErr)
		assert.NotErrorIs(t, err, domain.ErrInvalidCredentials)
	})
}

// ==================== Top up ====================

func TestTopUp(t *testing.T) {
	// table-driven test: beberapa input dengan hasil yang sama diuji dalam satu loop
	for _, amount := range []float64{0, -1000} {
		t.Run("nominal tidak valid ditolak sebelum menyentuh DB", func(t *testing.T) {
			repo := new(mocks.UserRepository)

			uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
			_, err := uc.TopUp(ctx, 7, domain.TopUpRequest{Amount: amount})

			assert.ErrorIs(t, err, domain.ErrInvalidAmount)
			repo.AssertNotCalled(t, "AddWallet", mock.Anything, mock.Anything, mock.Anything)
		})
	}

	t.Run("sukses: saldo terbaru dikembalikan", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("AddWallet", mock.Anything, 7, 50000.5).
			Return(&domain.User{ID: 7, Email: "budi@example.com", Role: domain.RoleUser, Wallet: 150000.5}, nil)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		res, err := uc.TopUp(ctx, 7, domain.TopUpRequest{Amount: 50000.5})

		require.NoError(t, err)
		assert.Equal(t, 150000.5, res.Wallet)
		repo.AssertExpectations(t)
	})

	t.Run("user sudah tidak ada", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("AddWallet", mock.Anything, 99, 1000.0).Return(nil, domain.ErrUserNotFound)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		_, err := uc.TopUp(ctx, 99, domain.TopUpRequest{Amount: 1000})

		assert.ErrorIs(t, err, domain.ErrUserNotFound)
	})
}

// ==================== Hapus akun sendiri ====================

func TestDeleteAccount(t *testing.T) {
	t.Run("sukses: user tanpa histori booking", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByID", mock.Anything, 7).Return(&domain.User{ID: 7, Role: domain.RoleUser}, nil)
		repo.On("Delete", mock.Anything, 7).Return(nil)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		err := uc.DeleteAccount(ctx, 7)

		require.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("sudah punya histori booking: ditolak", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByID", mock.Anything, 7).Return(&domain.User{ID: 7, Role: domain.RoleUser}, nil)
		repo.On("Delete", mock.Anything, 7).Return(domain.ErrUserHasBookings)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		err := uc.DeleteAccount(ctx, 7)

		assert.ErrorIs(t, err, domain.ErrUserHasBookings)
	})

	t.Run("admin tidak bisa menghapus akunnya sendiri", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByID", mock.Anything, 1).Return(&domain.User{ID: 1, Role: domain.RoleAdmin}, nil)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		err := uc.DeleteAccount(ctx, 1)

		assert.ErrorIs(t, err, domain.ErrAdminCannotDelete)
		repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})

	t.Run("akun sudah terhapus (token lama dipakai lagi)", func(t *testing.T) {
		repo := new(mocks.UserRepository)
		repo.On("FindByID", mock.Anything, 7).Return(nil, domain.ErrUserNotFound)

		uc := NewUserUsecase(repo, new(mocks.EmailSender), testSecret)
		err := uc.DeleteAccount(ctx, 7)

		assert.ErrorIs(t, err, domain.ErrUserNotFound)
		repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	})
}
