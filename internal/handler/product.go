package handler

import (
	"net/http"

	"camera-rental/internal/domain"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productUC domain.ProductUsecase
}

func NewProductHandler(productUC domain.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUC: productUC}
}

// GetAll godoc
//
//	@Summary		Daftar produk
//	@Description	Menampilkan semua produk beserta status (true = available, false = disewa/rusak/hilang). Bisa diakses user dan admin.
//	@Tags			products
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	domain.SuccessResponse{data=[]domain.ProductResponse}
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/products [get]
func (h *ProductHandler) GetAll(c *gin.Context) {
	products, err := h.productUC.GetAll(c.Request.Context())
	if err != nil {
		respondError(c, "get all products", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil mengambil daftar produk",
		Data:    products,
	})
}

// GetByID godoc
//
//	@Summary		Detail produk
//	@Description	Menampilkan satu produk berdasarkan id. Bisa diakses user dan admin.
//	@Tags			products
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id	path		int	true	"Product ID"
//	@Success		200	{object}	domain.SuccessResponse{data=domain.ProductResponse}
//	@Failure		400	{object}	domain.MessageResponse
//	@Failure		401	{object}	domain.MessageResponse
//	@Failure		404	{object}	domain.MessageResponse
//	@Failure		500	{object}	domain.MessageResponse
//	@Router			/products/{id} [get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	product, err := h.productUC.GetByID(c.Request.Context(), id)
	if err != nil {
		respondError(c, "get product", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "berhasil mengambil produk",
		Data:    product,
	})
}

// Create godoc
//
//	@Summary		Tambah produk (admin)
//	@Description	Menambah produk baru. Produk baru otomatis available (status true). rate = harga sewa per hari.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		domain.CreateProductRequest	true	"Data produk"
//	@Success		201		{object}	domain.SuccessResponse{data=domain.ProductResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		403		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/admin/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req domain.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	product, err := h.productUC.Create(c.Request.Context(), req)
	if err != nil {
		respondError(c, "create product", err)
		return
	}

	c.JSON(http.StatusCreated, domain.SuccessResponse{
		Message: "produk berhasil ditambahkan",
		Data:    product,
	})
}

// UpdateStatus godoc
//
//	@Summary		Ubah status produk (admin)
//	@Description	true = available (mis. kamera sudah dikembalikan), false = unavailable (rusak / hilang). Saat pembayaran berhasil, status otomatis menjadi false.
//	@Tags			admin
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int									true	"Product ID"
//	@Param			request	body		domain.UpdateProductStatusRequest	true	"Status baru"
//	@Success		200		{object}	domain.SuccessResponse{data=domain.ProductResponse}
//	@Failure		400		{object}	domain.MessageResponse
//	@Failure		401		{object}	domain.MessageResponse
//	@Failure		403		{object}	domain.MessageResponse
//	@Failure		404		{object}	domain.MessageResponse
//	@Failure		500		{object}	domain.MessageResponse
//	@Router			/admin/products/{id}/status [put]
func (h *ProductHandler) UpdateStatus(c *gin.Context) {
	id, ok := parseIDParam(c)
	if !ok {
		return
	}

	var req domain.UpdateProductStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, domain.MessageResponse{Message: "input tidak valid: " + err.Error()})
		return
	}

	product, err := h.productUC.UpdateStatus(c.Request.Context(), id, req)
	if err != nil {
		respondError(c, "update product status", err)
		return
	}

	c.JSON(http.StatusOK, domain.SuccessResponse{
		Message: "status produk berhasil diubah",
		Data:    product,
	})
}
