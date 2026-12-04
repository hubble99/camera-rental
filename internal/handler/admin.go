package handler

import (
	"net/http"

	"camera-rental/internal/domain"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	adminUC domain.AdminUsecase
}

func NewAdminHandler(adminUC domain.AdminUsecase) *AdminHandler {
	return &AdminHandler{adminUC: adminUC}
}

// CountUsers godoc
//
//	@Summary		Jumlah user (admin)
//	@Description	Menghitung jumlah akun dengan role user (admin tidak dihitung).
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.SuccessResponse{data=domain.UserCountResponse}
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		403	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/admin/users/count [get]
func (h *AdminHandler) CountUsers(c *gin.Context) {
	res, err := h.adminUC.CountUsers(c.Request.Context())
	if err != nil {
		respondError(c, "count users", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil menghitung jumlah user",
		Data:    res,
	})
}

// Revenue godoc
//
//	@Summary		Total revenue (admin)
//	@Description	Total nominal semua pembayaran berhasil (wallet + transfer) beserta jumlah transaksinya.
//	@Tags			admin
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.SuccessResponse{data=domain.RevenueResponse}
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		403	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/admin/revenue [get]
func (h *AdminHandler) Revenue(c *gin.Context) {
	res, err := h.adminUC.GetRevenue(c.Request.Context())
	if err != nil {
		respondError(c, "get revenue", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil mengambil revenue",
		Data:    res,
	})
}
