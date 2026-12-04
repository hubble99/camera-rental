package handler

import (
	"errors"
	"net/http"

	"camera-rental/internal/domain"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUC domain.UserUsecase
}

func NewUserHandler(userUC domain.UserUsecase) *UserHandler {
	return &UserHandler{userUC: userUC}
}

// Register godoc
//
//	@Summary		Register user baru
//	@Description	Membuat akun dengan role user dan wallet 0. Setelah berhasil, email notifikasi dikirim lewat Gmail di background (kalau email gagal, register tetap berhasil).
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.RegisterRequest	true	"Data register"
//	@Success		201		{object}	domain.SuccessResponse{data=domain.UserResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		409		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/users/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req domain.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	user, err := h.userUC.Register(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNameRequired):
			c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: err.Error()})
		case errors.Is(err, domain.ErrEmailExists):
			c.JSON(http.StatusConflict, domain.MessageResponse{Message: err.Error()})
		default:
			internalServerError(c, "register", err)
		}
		return
	}

	c.JSON(http.StatusCreated, domain.SuccessResponse{
		Message: "register berhasil",
		Data:    user,
	})
}

// Login godoc
//
//	@Summary		Login
//	@Description	Login dengan email dan password. Token yang didapat dipakai di header Authorization (format: Bearer <token>) dan berlaku 24 jam.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			request	body		domain.LoginRequest	true	"Email dan password"
//	@Success		200		{object}	domain.SuccessResponse{data=domain.LoginResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/users/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req domain.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	res, err := h.userUC.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			c.JSON(http.StatusUnauthorized, domain.MessageResponse{Message: err.Error()})
		default:
			internalServerError(c, "login", err)
		}
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "login berhasil",
		Data:    res,
	})
}

// Me godoc
//
//	@Summary		Profil user yang sedang login
//	@Description	Mengambil data user (termasuk saldo wallet) berdasarkan token JWT
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.SuccessResponse{data=domain.UserResponse}
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		404	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/users/me [get]
func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	user, err := h.userUC.GetProfile(c.Request.Context(), userID)
	if err != nil {
		respondError(c, "get profile", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil mengambil profil",
		Data:    user,
	})
}

// UpdateProfile godoc
//
//	@Summary		Ubah profil
//	@Description	Mengganti nama lengkap. Password ikut diganti kalau diisi (minimal 8 karakter); kosongkan kalau tidak ingin mengganti. Email tidak bisa diubah.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		domain.UpdateProfileRequest	true	"Data profil baru"
//	@Success		200		{object}	domain.SuccessResponse{data=domain.UserResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		404		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/users/me [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req domain.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	user, err := h.userUC.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		respondError(c, "update profile", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "profil berhasil diubah",
		Data:    user,
	})
}

// TopUp godoc
//
//	@Summary		Top up wallet
//	@Description	Menambah saldo wallet (simulasi, langsung masuk tanpa payment gateway). Maksimal Rp10.000.000 per transaksi.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		domain.TopUpRequest	true	"Nominal top up"
//	@Success		200		{object}	domain.SuccessResponse{data=domain.UserResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		404		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/users/topup [post]
func (h *UserHandler) TopUp(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	var req domain.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	user, err := h.userUC.TopUp(c.Request.Context(), userID, req)
	if err != nil {
		respondError(c, "top up", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "top up berhasil",
		Data:    user,
	})
}

// DeleteMe godoc
//
//	@Summary		Hapus akun sendiri
//	@Description	Menghapus akun user yang sedang login. Ditolak (409) bila akun sudah memiliki histori booking, supaya data transaksi dan revenue tetap utuh.
//	@Description	Akun admin tidak bisa dihapus (403). Setelah akun terhapus, token lama tidak bisa dipakai lagi untuk mengakses data akun (404).
//	@Tags			users
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.MessageResponse
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		403	{object}	domain.MessageResponse	"akun admin"
//	@Failure		404	{object}	domain.MessageResponse	"akun sudah tidak ada"
//	@Failure		409	{object}	domain.MessageResponse	"sudah memiliki histori booking"
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/users/me [delete]
func (h *UserHandler) DeleteMe(c *gin.Context) {
	userID, ok := currentUserID(c)
	if !ok {
		return
	}

	if err := h.userUC.DeleteAccount(c.Request.Context(), userID); err != nil {
		respondError(c, "delete account", err)
		return
	}

	c.JSON(http.StatusOK, domain.MessageResponse{Message: "akun berhasil dihapus"})
}
