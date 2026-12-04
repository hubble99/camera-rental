package usecase

import (
	"testing"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const (
	testUserID    = 1
	testBookingID = 10
	testProductID = 3
)

// newTestPayment menyiapkan usecase + repository palsu + transaction palsu.
// WithTx diatur Return(nil) = commit sukses. Maybe() = boleh tidak terpanggil
// (mis. saat payment_method tidak valid, WithTx memang tidak dipanggil).
func newTestPayment() (domain.PaymentUsecase, *mocks.PaymentRepository, *mocks.PaymentTx) {
	tx := new(mocks.PaymentTx)
	repo := &mocks.PaymentRepository{Tx: tx}
	repo.On("WithTx", mock.Anything, mock.Anything).Return(nil).Maybe()
	return NewPaymentUsecase(repo), repo, tx
}

// pendingBooking: booking pending yang belum expired, total Rp300.000.
func pendingBooking() *domain.Booking {
	return &domain.Booking{
		ID:          testBookingID,
		UserID:      testUserID,
		ProductID:   testProductID,
		BookingCode: "BK20261204-ABC123",
		TotalPrice:  300000,
		Status:      domain.BookingStatusPending,
	}
}

func availableProduct() *domain.Product {
	return &domain.Product{ID: testProductID, Name: "Sony A7 III", Rate: 100000, Status: true}
}

func payWith(method string) domain.PayRequest {
	return domain.PayRequest{PaymentMethod: method}
}

func TestPay_InvalidMethod(t *testing.T) {
	uc, repo, _ := newTestPayment()

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith("cash"))

	assert.ErrorIs(t, err, domain.ErrInvalidPaymentMethod)
	repo.AssertNotCalled(t, "WithTx", mock.Anything, mock.Anything)
}

func TestPay_BookingNotFound(t *testing.T) {
	uc, _, tx := newTestPayment()
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(nil, domain.ErrBookingNotFound)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	assert.ErrorIs(t, err, domain.ErrBookingNotFound)
	tx.AssertNotCalled(t, "LockProduct", mock.Anything, mock.Anything)
}

// Double pay: request kedua menunggu di LockBooking (FOR UPDATE), lalu
// membaca status "paid" yang sudah di-commit request pertama → harus ditolak.
func TestPay_AlreadyPaid(t *testing.T) {
	uc, _, tx := newTestPayment()
	booking := pendingBooking()
	booking.Status = domain.BookingStatusPaid
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(booking, nil)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	assert.ErrorIs(t, err, domain.ErrBookingAlreadyPaid)
	tx.AssertNotCalled(t, "LockWallet", mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "DeductWallet", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "CreatePayment", mock.Anything, mock.Anything)
}

func TestPay_StatusAlreadyExpired(t *testing.T) {
	uc, _, tx := newTestPayment()
	booking := pendingBooking()
	booking.Status = domain.BookingStatusExpired
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(booking, nil)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodTransfer))

	assert.ErrorIs(t, err, domain.ErrBookingExpired)
	tx.AssertNotCalled(t, "UpdateBookingStatus", mock.Anything, mock.Anything, mock.Anything)
}

// Booking masih "pending" tapi expires_at sudah lewat: status diubah jadi expired
// (transaction tetap di-commit), lalu error dikembalikan dan payment TIDAK dibuat.
func TestPay_PendingButPastExpiry(t *testing.T) {
	uc, repo, tx := newTestPayment()
	booking := pendingBooking()
	booking.IsExpired = true
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(booking, nil)
	tx.On("UpdateBookingStatus", mock.Anything, testBookingID, domain.BookingStatusExpired).Return(nil)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	assert.ErrorIs(t, err, domain.ErrBookingExpired)
	tx.AssertExpectations(t) // status expired benar-benar disimpan
	repo.AssertExpectations(t)
	tx.AssertNotCalled(t, "LockProduct", mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "CreatePayment", mock.Anything, mock.Anything)
}

// Dua user membayar kamera yang sama: user kedua menunggu di LockProduct,
// lalu membaca status false (sudah disewa user pertama) → ditolak.
func TestPay_ProductUnavailable(t *testing.T) {
	uc, _, tx := newTestPayment()
	product := availableProduct()
	product.Status = false
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(pendingBooking(), nil)
	tx.On("LockProduct", mock.Anything, testProductID).Return(product, nil)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodTransfer))

	assert.ErrorIs(t, err, domain.ErrProductUnavailable)
	tx.AssertNotCalled(t, "CreatePayment", mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "UpdateBookingStatus", mock.Anything, mock.Anything, mock.Anything)
}

func TestPay_InsufficientBalance(t *testing.T) {
	uc, _, tx := newTestPayment()
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(pendingBooking(), nil)
	tx.On("LockProduct", mock.Anything, testProductID).Return(availableProduct(), nil)
	tx.On("LockWallet", mock.Anything, testUserID).Return(299999.99, nil) // kurang 1 sen

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	assert.ErrorIs(t, err, domain.ErrInsufficientBalance)
	tx.AssertNotCalled(t, "DeductWallet", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "CreatePayment", mock.Anything, mock.Anything)
}

func TestPay_WalletSuccess(t *testing.T) {
	uc, _, tx := newTestPayment()
	paidAt := time.Date(2026, 12, 4, 10, 5, 0, 0, time.UTC)

	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(pendingBooking(), nil)
	tx.On("LockProduct", mock.Anything, testProductID).Return(availableProduct(), nil)
	tx.On("LockWallet", mock.Anything, testUserID).Return(300000.0, nil) // saldo pas
	tx.On("DeductWallet", mock.Anything, testUserID, 300000.0).Return(nil)
	tx.On("CreatePayment", mock.Anything, mock.MatchedBy(func(p *domain.Payment) bool {
		return p.BookingID == testBookingID && p.Amount == 300000 &&
			p.Method == domain.PaymentMethodWallet && p.Status == domain.PaymentStatusPaid
	})).Run(func(args mock.Arguments) {
		p := args.Get(1).(*domain.Payment)
		p.ID, p.PaidAt = 99, paidAt // meniru RETURNING id, paid_at
	}).Return(nil)
	tx.On("UpdateBookingStatus", mock.Anything, testBookingID, domain.BookingStatusPaid).Return(nil)
	tx.On("UpdateProductStatus", mock.Anything, testProductID, false).Return(nil)

	res, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	require.NoError(t, err)
	assert.Equal(t, domain.PaymentResponse{
		ID:            99,
		BookingID:     testBookingID,
		BookingCode:   "BK20261204-ABC123",
		Amount:        300000,
		PaymentMethod: domain.PaymentMethodWallet,
		PaymentStatus: domain.PaymentStatusPaid,
		PaidAt:        "2026-12-04 10:05:00",
	}, res)
	tx.AssertExpectations(t) // semua langkah (potong saldo, payment, paid, unavailable) terpanggil
}

// Transfer = simulasi payment gateway: saldo wallet sama sekali tidak disentuh.
func TestPay_TransferSuccess(t *testing.T) {
	uc, _, tx := newTestPayment()
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(pendingBooking(), nil)
	tx.On("LockProduct", mock.Anything, testProductID).Return(availableProduct(), nil)
	tx.On("CreatePayment", mock.Anything, mock.MatchedBy(func(p *domain.Payment) bool {
		return p.Method == domain.PaymentMethodTransfer && p.Amount == 300000
	})).Return(nil)
	tx.On("UpdateBookingStatus", mock.Anything, testBookingID, domain.BookingStatusPaid).Return(nil)
	tx.On("UpdateProductStatus", mock.Anything, testProductID, false).Return(nil)

	res, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodTransfer))

	require.NoError(t, err)
	assert.Equal(t, domain.PaymentMethodTransfer, res.PaymentMethod)
	tx.AssertNotCalled(t, "LockWallet", mock.Anything, mock.Anything)
	tx.AssertNotCalled(t, "DeductWallet", mock.Anything, mock.Anything, mock.Anything)
	tx.AssertExpectations(t)
}

// Jaring terakhir: kalau payment kedua lolos sampai INSERT, UNIQUE(booking_id)
// di DB menolaknya → repository mengembalikan ErrBookingAlreadyPaid → seluruh tx rollback.
func TestPay_UniqueViolationOnInsert(t *testing.T) {
	uc, _, tx := newTestPayment()
	tx.On("LockBooking", mock.Anything, testBookingID, testUserID).Return(pendingBooking(), nil)
	tx.On("LockProduct", mock.Anything, testProductID).Return(availableProduct(), nil)
	tx.On("LockWallet", mock.Anything, testUserID).Return(500000.0, nil)
	tx.On("DeductWallet", mock.Anything, testUserID, 300000.0).Return(nil)
	tx.On("CreatePayment", mock.Anything, mock.Anything).Return(domain.ErrBookingAlreadyPaid)

	_, err := uc.Pay(ctx, testUserID, testBookingID, payWith(domain.PaymentMethodWallet))

	assert.ErrorIs(t, err, domain.ErrBookingAlreadyPaid)
	tx.AssertNotCalled(t, "UpdateBookingStatus", mock.Anything, mock.Anything, mock.Anything)
}
