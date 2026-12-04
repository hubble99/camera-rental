package domain

import (
	"context"
	"errors"
)

// ========== Entity ==========

// Product mencerminkan satu baris di tabel products.
type Product struct {
	ID          int
	Name        string
	Package     string // kolom boleh NULL di DB → dibaca sebagai "" (lihat COALESCE di repository)
	Rate        int    // harga sewa per hari
	Status      bool   // true = available, false = disewa / rusak / hilang
	Description string // boleh NULL di DB → ""
}

// ========== Error ==========

var (
	ErrProductNotFound       = errors.New("produk tidak ditemukan")
	ErrProductUnavailable    = errors.New("produk sedang tidak tersedia")
	ErrProductNameRequired   = errors.New("nama produk tidak boleh kosong")
	ErrProductStatusRequired = errors.New("status wajib diisi (true/false)")
)

// ========== Request & Response ==========

// CreateProductRequest: body JSON untuk POST /admin/products (admin).
// Status tidak dikirim: produk baru otomatis available (DEFAULT TRUE di DB).
type CreateProductRequest struct {
	Name        string `json:"name" binding:"required,max=100" example:"Sony A7 III"`
	Package     string `json:"package" binding:"max=255" example:"Body + lensa 28-70mm + 2 baterai"`
	Rate        int    `json:"rate" binding:"required,gt=0" example:"250000"`
	Description string `json:"description" example:"Kamera mirrorless full frame"`
}

// UpdateProductStatusRequest: body JSON untuk PUT /admin/products/:id/status.
// Pakai *bool, bukan bool: binding "required" pada bool biasa menolak nilai false
// (Gin menganggap false = kosong). Dengan pointer, nil = tidak dikirim, false = valid.
type UpdateProductStatusRequest struct {
	Status *bool `json:"status" binding:"required" example:"true"`
}

type ProductResponse struct {
	ID          int    `json:"id" example:"1"`
	Name        string `json:"name" example:"Sony A7 III"`
	Package     string `json:"package" example:"Body + lensa 28-70mm + 2 baterai"`
	Rate        int    `json:"rate" example:"250000"`
	Status      bool   `json:"status" example:"true"`
	Description string `json:"description" example:"Kamera mirrorless full frame"`
}

// ========== Interface ==========

type ProductRepository interface {
	FindAll(ctx context.Context) ([]Product, error)
	FindByID(ctx context.Context, id int) (*Product, error)
	Create(ctx context.Context, product *Product) error
	UpdateStatus(ctx context.Context, id int, status bool) (*Product, error)
}

type ProductUsecase interface {
	GetAll(ctx context.Context) ([]ProductResponse, error)
	GetByID(ctx context.Context, id int) (ProductResponse, error)
	Create(ctx context.Context, req CreateProductRequest) (ProductResponse, error)
	UpdateStatus(ctx context.Context, id int, req UpdateProductStatusRequest) (ProductResponse, error)
}
