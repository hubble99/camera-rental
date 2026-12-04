package handler

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"camera-rental/internal/domain"
	"camera-rental/internal/middleware"

	"github.com/gin-gonic/gin"
)

// currentUserID mengambil user_id dari token (disimpan oleh middleware JWTAuth).
// Kalau tidak ada, langsung kirim 401.
func currentUserID(c *gin.Context) (int, bool) {
	id, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, domain.MessageResponse{Message: "unauthenticated"})
		return 0, false
	}
	return id, true
}

// parseIDParam membaca :id dari URL. Kalau bukan angka positif, kirim 400.
func parseIDParam(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "id harus berupa angka positif"})
		return 0, false
	}
	return id, true
}

// internalServerError mencatat detail error di log server dan mengirim pesan umum ke client.
// Detail error tidak dikirim ke client supaya info internal (query, nama tabel) tidak bocor.
func internalServerError(c *gin.Context, action string, err error) {
	log.Printf("%s: %v", action, err)
	c.JSON(http.StatusInternalServerError, domain.MessageResponse{Message: "terjadi kesalahan pada server"})
}

// respondError mengubah error dari usecase menjadi status HTTP yang sesuai.
// Semua handler (kecuali register & login yang punya aturan khusus) memakai fungsi ini,
// supaya pemetaan error → status code ada di SATU tempat dan konsisten.
func respondError(c *gin.Context, action string, err error) {
	switch {
	// 400: input / aturan bisnis yang dilanggar oleh request itu sendiri
	case errors.Is(err, domain.ErrNameRequired),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrProductNameRequired),
		errors.Is(err, domain.ErrProductStatusRequired),
		errors.Is(err, domain.ErrInvalidDateFormat),
		errors.Is(err, domain.ErrStartDateInPast),
		errors.Is(err, domain.ErrEndBeforeStart),
		errors.Is(err, domain.ErrBookingTooLong),
		errors.Is(err, domain.ErrBookingExpired),
		errors.Is(err, domain.ErrInsufficientBalance),
		errors.Is(err, domain.ErrInvalidPaymentMethod):
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: err.Error()})

	// 403: user dikenali (token valid) tapi tidak boleh melakukan aksi ini
	case errors.Is(err, domain.ErrAdminCannotDelete):
		c.JSON(http.StatusForbidden, domain.MessageResponse{Message: err.Error()})

	// 404: data yang dicari tidak ada (atau bukan milik user ini)
	case errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrProductNotFound),
		errors.Is(err, domain.ErrBookingNotFound):
		c.JSON(http.StatusNotFound, domain.MessageResponse{Message: err.Error()})

	// 409: bentrok dengan kondisi data saat ini
	case errors.Is(err, domain.ErrProductUnavailable),
		errors.Is(err, domain.ErrBookingAlreadyPaid),
		errors.Is(err, domain.ErrUserHasBookings):
		c.JSON(http.StatusConflict, domain.MessageResponse{Message: err.Error()})

	default:
		internalServerError(c, action, err)
	}
}
