package usecase

import (
	"errors"
	"strings"
	"testing"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// "Hari ini" dibuat tetap (4 Des 2026) supaya hasil test tidak berubah tergantung tanggal test dijalankan.
var fixedNow = time.Date(2026, 12, 4, 10, 0, 0, 0, time.Local)

// newTestBookingUsecase membuat usecase dengan jam palsu.
// Bisa mengisi field "now" karena test ini berada di package yang sama (usecase).
func newTestBookingUsecase(bookingRepo *mocks.BookingRepository, productRepo *mocks.ProductRepository) *bookingUsecase {
	return &bookingUsecase{
		bookingRepo:   bookingRepo,
		productRepo:   productRepo,
		expiryMinutes: 30,
		now:           func() time.Time { return fixedNow },
	}
}

func TestCreateBooking_Validation(t *testing.T) {
	tests := []struct {
		name    string
		start   string
		end     string
		wantErr error
	}{
		{"format start_date salah", "04-12-2026", "2026-12-06", domain.ErrInvalidDateFormat},
		{"format end_date salah", "2026-12-04", "besok", domain.ErrInvalidDateFormat},
		{"start_date kemarin", "2026-12-03", "2026-12-06", domain.ErrStartDateInPast},
		{"end_date sebelum start_date", "2026-12-10", "2026-12-08", domain.ErrEndBeforeStart},
		{"lebih dari 30 hari", "2026-12-05", "2027-01-04", domain.ErrBookingTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bookingRepo := new(mocks.BookingRepository)
			productRepo := new(mocks.ProductRepository)

			uc := newTestBookingUsecase(bookingRepo, productRepo)
			_, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 3, StartDate: tt.start, EndDate: tt.end})

			assert.ErrorIs(t, err, tt.wantErr)
			// validasi gagal → tidak boleh ada query ke DB sama sekali
			productRepo.AssertNotCalled(t, "FindByID", mock.Anything, mock.Anything)
			bookingRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestCreateBooking(t *testing.T) {
	camera := &domain.Product{ID: 3, Name: "Sony A7 III", Rate: 100000, Status: true}

	t.Run("sukses: total = rate x hari (inklusif), status pending", func(t *testing.T) {
		bookingRepo := new(mocks.BookingRepository)
		productRepo := new(mocks.ProductRepository)
		productRepo.On("FindByID", mock.Anything, 3).Return(camera, nil)

		expiresAt := fixedNow.Add(30 * time.Minute)
		bookingRepo.On("Create", mock.Anything, mock.MatchedBy(func(b *domain.Booking) bool {
			return b.UserID == 1 && b.ProductID == 3 && b.TotalPrice == 300000 &&
				strings.HasPrefix(b.BookingCode, "BK20261204-")
		}), 30).Run(func(args mock.Arguments) {
			// meniru RETURNING id, booking_status, expires_at, created_at dari DB
			b := args.Get(1).(*domain.Booking)
			b.ID, b.Status, b.ExpiresAt, b.CreatedAt = 10, domain.BookingStatusPending, expiresAt, fixedNow
		}).Return(nil)

		uc := newTestBookingUsecase(bookingRepo, productRepo)
		res, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 3, StartDate: "2026-12-04", EndDate: "2026-12-06"})

		require.NoError(t, err)
		assert.Equal(t, 10, res.ID)
		assert.Equal(t, 3, res.TotalDays) // 4, 5, 6 Des
		assert.Equal(t, 300000.0, res.TotalPrice)
		assert.Equal(t, domain.BookingStatusPending, res.BookingStatus)
		assert.Equal(t, "Sony A7 III", res.ProductName)
		assert.Len(t, res.BookingCode, len("BK20261204-ABCDEF"))
		bookingRepo.AssertExpectations(t)
	})

	t.Run("batas atas tepat 30 hari masih boleh", func(t *testing.T) {
		bookingRepo := new(mocks.BookingRepository)
		productRepo := new(mocks.ProductRepository)
		productRepo.On("FindByID", mock.Anything, 3).Return(camera, nil)
		bookingRepo.On("Create", mock.Anything, mock.MatchedBy(func(b *domain.Booking) bool {
			return b.TotalPrice == 3000000
		}), 30).Return(nil)

		uc := newTestBookingUsecase(bookingRepo, productRepo)
		_, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 3, StartDate: "2026-12-05", EndDate: "2027-01-03"})

		require.NoError(t, err)
		bookingRepo.AssertExpectations(t)
	})

	t.Run("produk tidak ditemukan", func(t *testing.T) {
		bookingRepo := new(mocks.BookingRepository)
		productRepo := new(mocks.ProductRepository)
		productRepo.On("FindByID", mock.Anything, 99).Return(nil, domain.ErrProductNotFound)

		uc := newTestBookingUsecase(bookingRepo, productRepo)
		_, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 99, StartDate: "2026-12-05", EndDate: "2026-12-06"})

		assert.ErrorIs(t, err, domain.ErrProductNotFound)
		bookingRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("produk unavailable (disewa / rusak / hilang)", func(t *testing.T) {
		bookingRepo := new(mocks.BookingRepository)
		productRepo := new(mocks.ProductRepository)
		productRepo.On("FindByID", mock.Anything, 3).Return(&domain.Product{ID: 3, Rate: 100000, Status: false}, nil)

		uc := newTestBookingUsecase(bookingRepo, productRepo)
		_, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 3, StartDate: "2026-12-05", EndDate: "2026-12-06"})

		assert.ErrorIs(t, err, domain.ErrProductUnavailable)
		bookingRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("gagal simpan ke DB: error diteruskan", func(t *testing.T) {
		dbErr := errors.New("insert booking: connection reset")
		bookingRepo := new(mocks.BookingRepository)
		productRepo := new(mocks.ProductRepository)
		productRepo.On("FindByID", mock.Anything, 3).Return(camera, nil)
		bookingRepo.On("Create", mock.Anything, mock.Anything, 30).Return(dbErr)

		uc := newTestBookingUsecase(bookingRepo, productRepo)
		_, err := uc.Create(ctx, 1, domain.CreateBookingRequest{ProductID: 3, StartDate: "2026-12-05", EndDate: "2026-12-06"})

		assert.ErrorIs(t, err, dbErr)
	})
}
