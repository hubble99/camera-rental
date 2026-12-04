package usecase

import (
	"context"

	"camera-rental/internal/domain"
)

type paymentUsecase struct {
	paymentRepo domain.PaymentRepository
}

func NewPaymentUsecase(paymentRepo domain.PaymentRepository) domain.PaymentUsecase {
	return &paymentUsecase{paymentRepo: paymentRepo}
}

// Pay membayar booking. Semua langkah berjalan dalam SATU transaction:
// kalau satu langkah gagal, semua perubahan dibatalkan (saldo tidak terpotong, dst).
//
// Urutan kunci selalu booking → product → wallet. Urutan yang konsisten
// mencegah deadlock (dua transaction saling menunggu kunci milik satu sama lain).
func (u *paymentUsecase) Pay(ctx context.Context, userID, bookingID int, req domain.PayRequest) (domain.PaymentResponse, error) {
	method := req.PaymentMethod
	if method != domain.PaymentMethodWallet && method != domain.PaymentMethodTransfer {
		return domain.PaymentResponse{}, domain.ErrInvalidPaymentMethod
	}

	var (
		payment     domain.Payment
		bookingCode string
		justExpired bool // booking baru saja ditandai expired di transaction ini
	)

	err := u.paymentRepo.WithTx(ctx, func(tx domain.PaymentTx) error {
		// 1. kunci booking (404 kalau tidak ada / milik user lain)
		booking, err := tx.LockBooking(ctx, bookingID, userID)
		if err != nil {
			return err
		}
		bookingCode = booking.BookingCode

		// 2. cek status booking
		switch booking.Status {
		case domain.BookingStatusPaid:
			return domain.ErrBookingAlreadyPaid
		case domain.BookingStatusExpired:
			return domain.ErrBookingExpired
		}

		// 3. pending tapi sudah lewat batas waktu → tandai expired.
		// Sengaja return nil (COMMIT) supaya perubahan status tersimpan;
		// kalau return error, update ini ikut di-rollback dan booking tetap "pending".
		// Error-nya dikirim SETELAH transaction selesai (lihat bawah).
		if booking.IsExpired {
			if err := tx.UpdateBookingStatus(ctx, booking.ID, domain.BookingStatusExpired); err != nil {
				return err
			}
			justExpired = true
			return nil
		}

		// 4. kunci produk: tolak kalau sudah disewa orang lain / rusak / hilang
		product, err := tx.LockProduct(ctx, booking.ProductID)
		if err != nil {
			return err
		}
		if !product.Status {
			return domain.ErrProductUnavailable
		}

		// 5. khusus wallet: cek & potong saldo. Transfer = simulasi gateway, saldo tidak berubah.
		if method == domain.PaymentMethodWallet {
			balance, err := tx.LockWallet(ctx, userID)
			if err != nil {
				return err
			}
			if balance < booking.TotalPrice {
				return domain.ErrInsufficientBalance
			}
			if err := tx.DeductWallet(ctx, userID, booking.TotalPrice); err != nil {
				return err
			}
		}

		// 6. catat payment, booking jadi paid, produk jadi unavailable
		payment = domain.Payment{
			BookingID: booking.ID,
			Amount:    booking.TotalPrice,
			Method:    method,
			Status:    domain.PaymentStatusPaid,
		}
		if err := tx.CreatePayment(ctx, &payment); err != nil {
			return err
		}
		if err := tx.UpdateBookingStatus(ctx, booking.ID, domain.BookingStatusPaid); err != nil {
			return err
		}
		return tx.UpdateProductStatus(ctx, product.ID, false)
	})
	if err != nil {
		return domain.PaymentResponse{}, err
	}
	if justExpired {
		return domain.PaymentResponse{}, domain.ErrBookingExpired
	}

	return toPaymentResponse(payment, bookingCode), nil
}
