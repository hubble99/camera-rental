package handler

import (
	"net/http"

	"camera-rental/internal/domain"

	"github.com/gin-gonic/gin"
)

type BookingHandler struct {
	bookingUC domain.BookingUsecase
	paymentUC domain.PaymentUsecase
}

func NewBookingHandler(bookingUC domain.BookingUsecase, paymentUC domain.PaymentUsecase) *BookingHandler {
	return &BookingHandler{bookingUC: bookingUC, paymentUC: paymentUC}
}

// Create godoc
//
//	@Summary		Buat booking
//	@Description	Memilih produk dan tanggal sewa (format YYYY-MM-DD, inklusif: 10 s/d 12 = 3 hari, maksimal 30 hari). total_price = rate x jumlah hari.
//	@Description	Booking berstatus pending dan harus dibayar sebelum expires_at. Status produk belum berubah sampai pembayaran berhasil.
//	@Tags			bookings
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		domain.CreateBookingRequest	true	"Produk dan tanggal sewa"
//	@Success		201		{object}	domain.SuccessResponse{data=domain.BookingResponse}
//	@Failure		400		{object}	domain.MessageResponse	"format/rentang tanggal salah"
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		404		{object}	domain.MessageResponse	"produk tidak ditemukan"
//	@Failure		409		{object}	domain.MessageResponse	"produk sedang tidak tersedia"
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/bookings [post]
func (h *BookingHandler) Create(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req domain.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	booking, err := h.bookingUC.Create(c.Request.Context(), userID, req)
	if err != nil {
		respondError(c, "create booking", err)
		return
	}

	c.JSON(http.StatusCreated, domain.SuccessResponse{
		Message: "booking berhasil dibuat, silakan bayar sebelum " + booking.ExpiresAt,
		Data:    booking,
	})
}

// GetMine godoc
//
//	@Summary		Histori booking saya
//	@Description	Menampilkan semua booking milik user yang login, terbaru di atas.
//	@Description	Booking pending yang melewati expires_at baru berubah menjadi expired saat endpoint bayar dipanggil.
//	@Tags			bookings
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.SuccessResponse{data=[]domain.BookingResponse}
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/bookings [get]
func (h *BookingHandler) GetMine(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	bookings, err := h.bookingUC.GetMyBookings(c.Request.Context(), userID)
	if err != nil {
		respondError(c, "get my bookings", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil mengambil histori booking",
		Data:    bookings,
	})
}

// Pay godoc
//
//	@Summary		Bayar booking
//	@Description	payment_method "wallet" memotong saldo wallet. "transfer" mensimulasikan payment gateway yang selalu sukses (belum ada integrasi pihak ketiga), saldo tidak berubah.
//	@Description	Gagal bila booking expired (status booking berubah menjadi expired), saldo kurang, atau produk sudah tidak tersedia; data payment tidak disimpan.
//	@Description	Bila berhasil: payment tercatat, booking menjadi paid, dan produk menjadi unavailable.
//	@Tags			bookings
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int					true	"Booking ID"
//	@Param			request	body		domain.PayRequest	true	"Metode pembayaran"
//	@Success		201		{object}	domain.SuccessResponse{data=domain.PaymentResponse}
//	@Failure		400		{object}	domain.MessageResponse	"booking expired / saldo tidak cukup / input salah"
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		404		{object}	domain.MessageResponse	"booking tidak ditemukan"
//	@Failure		409		{object}	domain.MessageResponse	"booking sudah dibayar / produk tidak tersedia"
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/bookings/{id}/pay [post]
func (h *BookingHandler) Pay(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	bookingID, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req domain.PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	payment, err := h.paymentUC.Pay(c.Request.Context(), userID, bookingID, req)
	if err != nil {
		respondError(c, "pay booking", err)
		return
	}

	// 201: pembayaran membuat data baru (baris di tabel payments)
	c.JSON(http.StatusCreated, domain.SuccessResponse{
		Message: "pembayaran berhasil",
		Data:    payment,
	})
}
