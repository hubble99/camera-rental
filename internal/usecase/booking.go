package usecase

import (
	"context"
	"time"

	"camera-rental/internal/domain"
)

// maxBookingDays: batas lama sewa supaya total harga tidak absurd.
const maxBookingDays = 30

type bookingUsecase struct {
	bookingRepo   domain.BookingRepository
	productRepo   domain.ProductRepository
	expiryMinutes int // berapa menit booking pending boleh dibayar

	// now: sumber "jam sekarang". Default time.Now; di unit test bisa diganti
	// dengan tanggal tetap supaya test "tanggal di masa lalu" tidak bergantung hari ini.
	now func() time.Time
}

func NewBookingUsecase(bookingRepo domain.BookingRepository, productRepo domain.ProductRepository, expiryMinutes int) domain.BookingUsecase {
	return &bookingUsecase{
		bookingRepo:   bookingRepo,
		productRepo:   productRepo,
		expiryMinutes: expiryMinutes,
		now:           time.Now,
	}
}

// Create membuat booking pending. Status produk TIDAK diubah di sini:
// produk baru menjadi unavailable saat pembayaran berhasil.
func (u *bookingUsecase) Create(ctx context.Context, userID int, req domain.CreateBookingRequest) (domain.BookingResponse, error) {
	start, err := time.Parse(dateLayout, req.StartDate)
	if err != nil {
		return domain.BookingResponse{}, domain.ErrInvalidDateFormat
	}
	end, err := time.Parse(dateLayout, req.EndDate)
	if err != nil {
		return domain.BookingResponse{}, domain.ErrInvalidDateFormat
	}

	// "hari ini" dalam bentuk tanggal saja (jam 00:00), dengan zona yang sama
	// seperti hasil time.Parse (UTC), supaya perbandingannya apel dengan apel.
	n := u.now()
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC)

	if start.Before(today) {
		return domain.BookingResponse{}, domain.ErrStartDateInPast
	}
	if end.Before(start) {
		return domain.BookingResponse{}, domain.ErrEndBeforeStart
	}

	days := countDays(start, end)
	if days > maxBookingDays {
		return domain.BookingResponse{}, domain.ErrBookingTooLong
	}

	product, err := u.productRepo.FindByID(ctx, req.ProductID)
	if err != nil {
		return domain.BookingResponse{}, err
	}
	if !product.Status {
		return domain.BookingResponse{}, domain.ErrProductUnavailable
	}

	code, err := newBookingCode(n)
	if err != nil {
		return domain.BookingResponse{}, err
	}

	booking := domain.Booking{
		UserID:      userID,
		ProductID:   product.ID,
		ProductName: product.Name,
		BookingCode: code,
		StartDate:   start,
		EndDate:     end,
		TotalPrice:  float64(product.Rate * days), // harga per hari x lama sewa
	}

	if err := u.bookingRepo.Create(ctx, &booking, u.expiryMinutes); err != nil {
		return domain.BookingResponse{}, err
	}

	return toBookingResponse(booking), nil
}

// GetMyBookings mengambil histori booking milik user yang login.
// Catatan: booking pending yang sudah lewat expires_at tetap tampil "pending"
// sampai endpoint bayar dipanggil (expiry dicek saat bayar).
func (u *bookingUsecase) GetMyBookings(ctx context.Context, userID int) ([]domain.BookingResponse, error) {
	bookings, err := u.bookingRepo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	res := make([]domain.BookingResponse, 0, len(bookings))
	for _, b := range bookings {
		res = append(res, toBookingResponse(b))
	}
	return res, nil
}
