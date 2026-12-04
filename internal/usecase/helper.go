package usecase

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"camera-rental/internal/domain"
)

// normalizeEmail agar "Budi@X.com " dan "budi@x.com" dianggap email yang sama.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ========== Konversi entity → response ==========

func toUserResponse(u domain.User) domain.UserResponse {
	return domain.UserResponse{
		ID:       u.ID,
		Email:    u.Email,
		FullName: u.FullName,
		Role:     u.Role,
		Wallet:   u.Wallet,
	}
}

func toProductResponse(p domain.Product) domain.ProductResponse {
	return domain.ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Package:     p.Package,
		Rate:        p.Rate,
		Status:      p.Status,
		Description: p.Description,
	}
}

// ========== Booking & payment ==========

// dateLayout: format tanggal "YYYY-MM-DD" (Go memakai tanggal contoh 2006-01-02 sebagai pola).
const dateLayout = "2006-01-02"

// dateTimeLayout: format jam untuk response. Tanpa zona waktu karena kolom DB bertipe TIMESTAMP.
const dateTimeLayout = "2006-01-02 15:04:05"

// countDays menghitung lama sewa secara inklusif: 10 s/d 12 = 3 hari, 10 s/d 10 = 1 hari.
func countDays(start, end time.Time) int {
	return int(end.Sub(start).Hours()/24) + 1
}

// newBookingCode membuat kode unik, contoh: BK20261204-A1B2C3.
// 3 byte acak = 16 juta kemungkinan per hari; kalau tetap bentrok, UNIQUE di DB menolaknya.
func newBookingCode(now time.Time) (string, error) {
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate booking code: %w", err)
	}
	return "BK" + now.Format("20060102") + "-" + strings.ToUpper(hex.EncodeToString(b)), nil
}

func toBookingResponse(b domain.Booking) domain.BookingResponse {
	return domain.BookingResponse{
		ID:            b.ID,
		BookingCode:   b.BookingCode,
		ProductID:     b.ProductID,
		ProductName:   b.ProductName,
		StartDate:     b.StartDate.Format(dateLayout),
		EndDate:       b.EndDate.Format(dateLayout),
		TotalDays:     countDays(b.StartDate, b.EndDate),
		TotalPrice:    b.TotalPrice,
		BookingStatus: b.Status,
		ExpiresAt:     b.ExpiresAt.Format(dateTimeLayout),
		CreatedAt:     b.CreatedAt.Format(dateTimeLayout),
	}
}

func toPaymentResponse(p domain.Payment, bookingCode string) domain.PaymentResponse {
	return domain.PaymentResponse{
		ID:            p.ID,
		BookingID:     p.BookingID,
		BookingCode:   bookingCode,
		Amount:        p.Amount,
		PaymentMethod: p.Method,
		PaymentStatus: p.Status,
		PaidAt:        p.PaidAt.Format(dateTimeLayout),
	}
}
