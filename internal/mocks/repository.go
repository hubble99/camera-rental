// Package mocks berisi implementasi PALSU dari interface di package domain,
// dipakai di unit test supaya test tidak butuh database atau Gmail sungguhan.
//
// Cara kerja mock testify:
//  1. Di test, atur dulu "kalau dipanggil dengan argumen X, kembalikan Y":
//     repo.On("FindByID", mock.Anything, 7).Return(&user, nil)
//  2. Method mock memanggil m.Called(...) → testify mencari aturan yang cocok
//     lalu mengembalikan nilai dari .Return(...).
//  3. Di akhir test, repo.AssertExpectations(t) memastikan semua aturan
//     benar-benar terpanggil, dan AssertNotCalled memastikan suatu method tidak dipanggil.
package mocks

import (
	"context"

	"camera-rental/internal/domain"

	"github.com/stretchr/testify/mock"
)

// Pengecekan saat compile: kalau mock tidak lengkap mengikuti interface, build gagal.
var (
	_ domain.UserRepository    = (*UserRepository)(nil)
	_ domain.EmailSender       = (*EmailSender)(nil)
	_ domain.ProductRepository = (*ProductRepository)(nil)
	_ domain.BookingRepository = (*BookingRepository)(nil)
	_ domain.PaymentRepository = (*PaymentRepository)(nil)
	_ domain.PaymentTx         = (*PaymentTx)(nil)
)

// ptr mengambil hasil ke-i sebagai pointer. Kalau test mengisi .Return(nil, err),
// args.Get(i) bernilai nil (tanpa tipe) dan tidak bisa langsung di-cast, jadi dicek dulu.
func ptr[T any](args mock.Arguments, i int) *T {
	v := args.Get(i)
	if v == nil {
		return nil
	}
	return v.(*T)
}

// ========== UserRepository ==========

type UserRepository struct{ mock.Mock }

func (m *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	return ptr[domain.User](args, 0), args.Error(1)
}

func (m *UserRepository) FindByID(ctx context.Context, id int) (*domain.User, error) {
	args := m.Called(ctx, id)
	return ptr[domain.User](args, 0), args.Error(1)
}

func (m *UserRepository) UpdateProfile(ctx context.Context, user *domain.User) error {
	return m.Called(ctx, user).Error(0)
}

func (m *UserRepository) AddWallet(ctx context.Context, userID int, amount float64) (*domain.User, error) {
	args := m.Called(ctx, userID, amount)
	return ptr[domain.User](args, 0), args.Error(1)
}

func (m *UserRepository) CountByRole(ctx context.Context, role string) (int, error) {
	args := m.Called(ctx, role)
	return args.Int(0), args.Error(1)
}

func (m *UserRepository) Delete(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}

// ========== EmailSender (pihak ketiga) ==========

type EmailSender struct{ mock.Mock }

func (m *EmailSender) SendRegisterNotification(to, fullName string) error {
	return m.Called(to, fullName).Error(0)
}

// ========== ProductRepository ==========

type ProductRepository struct{ mock.Mock }

func (m *ProductRepository) FindAll(ctx context.Context) ([]domain.Product, error) {
	args := m.Called(ctx)
	products, _ := args.Get(0).([]domain.Product)
	return products, args.Error(1)
}

func (m *ProductRepository) FindByID(ctx context.Context, id int) (*domain.Product, error) {
	args := m.Called(ctx, id)
	return ptr[domain.Product](args, 0), args.Error(1)
}

func (m *ProductRepository) Create(ctx context.Context, product *domain.Product) error {
	return m.Called(ctx, product).Error(0)
}

func (m *ProductRepository) UpdateStatus(ctx context.Context, id int, status bool) (*domain.Product, error) {
	args := m.Called(ctx, id, status)
	return ptr[domain.Product](args, 0), args.Error(1)
}

// ========== BookingRepository ==========

type BookingRepository struct{ mock.Mock }

func (m *BookingRepository) Create(ctx context.Context, booking *domain.Booking, expiryMinutes int) error {
	return m.Called(ctx, booking, expiryMinutes).Error(0)
}

func (m *BookingRepository) FindByUserID(ctx context.Context, userID int) ([]domain.Booking, error) {
	args := m.Called(ctx, userID)
	bookings, _ := args.Get(0).([]domain.Booking)
	return bookings, args.Error(1)
}

// ========== PaymentRepository + PaymentTx ==========

// PaymentRepository palsu. Tx adalah PaymentTx palsu yang akan diberikan ke fn.
type PaymentRepository struct {
	mock.Mock
	Tx *PaymentTx
}

// WithTx palsu meniru perilaku aslinya tanpa database:
//   - jalankan fn dengan Tx palsu (jadi semua langkah di usecase benar-benar dieksekusi)
//   - fn error → kembalikan error itu (anggap "rollback")
//   - fn sukses → kembalikan nilai dari .Return(...) (nil = "commit" sukses,
//     atau isi error untuk mensimulasikan commit gagal)
func (m *PaymentRepository) WithTx(ctx context.Context, fn func(tx domain.PaymentTx) error) error {
	args := m.Called(ctx, fn)
	if err := fn(m.Tx); err != nil {
		return err
	}
	return args.Error(0)
}

func (m *PaymentRepository) TotalRevenue(ctx context.Context) (float64, int, error) {
	args := m.Called(ctx)
	return args.Get(0).(float64), args.Int(1), args.Error(2)
}

type PaymentTx struct{ mock.Mock }

func (m *PaymentTx) LockBooking(ctx context.Context, bookingID, userID int) (*domain.Booking, error) {
	args := m.Called(ctx, bookingID, userID)
	return ptr[domain.Booking](args, 0), args.Error(1)
}

func (m *PaymentTx) LockProduct(ctx context.Context, productID int) (*domain.Product, error) {
	args := m.Called(ctx, productID)
	return ptr[domain.Product](args, 0), args.Error(1)
}

func (m *PaymentTx) LockWallet(ctx context.Context, userID int) (float64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(float64), args.Error(1)
}

func (m *PaymentTx) DeductWallet(ctx context.Context, userID int, amount float64) error {
	return m.Called(ctx, userID, amount).Error(0)
}

func (m *PaymentTx) CreatePayment(ctx context.Context, payment *domain.Payment) error {
	return m.Called(ctx, payment).Error(0)
}

func (m *PaymentTx) UpdateBookingStatus(ctx context.Context, bookingID int, status string) error {
	return m.Called(ctx, bookingID, status).Error(0)
}

func (m *PaymentTx) UpdateProductStatus(ctx context.Context, productID int, status bool) error {
	return m.Called(ctx, productID, status).Error(0)
}
