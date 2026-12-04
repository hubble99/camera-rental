package usecase

import (
	"context"
	"strings"

	"camera-rental/internal/domain"
)

type productUsecase struct {
	productRepo domain.ProductRepository
}

func NewProductUsecase(productRepo domain.ProductRepository) domain.ProductUsecase {
	return &productUsecase{productRepo: productRepo}
}

func (u *productUsecase) GetAll(ctx context.Context) ([]domain.ProductResponse, error) {
	products, err := u.productRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}

	res := make([]domain.ProductResponse, 0, len(products))
	for _, p := range products {
		res = append(res, toProductResponse(p))
	}

	return res, nil
}

func (u *productUsecase) GetByID(ctx context.Context, id int) (domain.ProductResponse, error) {
	product, err := u.productRepo.FindByID(ctx, id)
	if err != nil {
		return domain.ProductResponse{}, err
	}
	return toProductResponse(*product), nil
}

// Create menambah produk baru (admin). Produk baru otomatis available.
func (u *productUsecase) Create(ctx context.Context, req domain.CreateProductRequest) (domain.ProductResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return domain.ProductResponse{}, domain.ErrProductNameRequired
	}

	product := domain.Product{
		Name:        name,
		Package:     strings.TrimSpace(req.Package),
		Rate:        req.Rate,
		Description: strings.TrimSpace(req.Description),
	}

	if err := u.productRepo.Create(ctx, &product); err != nil {
		return domain.ProductResponse{}, err
	}

	return toProductResponse(product), nil
}

// UpdateStatus mengubah status available/unavailable (admin).
// Dipakai saat kamera kembali dari sewa (true), atau rusak/hilang (false).
func (u *productUsecase) UpdateStatus(ctx context.Context, id int, req domain.UpdateProductStatusRequest) (domain.ProductResponse, error) {
	// binding "required" di handler sudah menolak nil; dicek lagi supaya tidak panic
	// kalau usecase dipanggil dari tempat lain (mis. unit test)
	if req.Status == nil {
		return domain.ProductResponse{}, domain.ErrProductStatusRequired
	}

	product, err := u.productRepo.UpdateStatus(ctx, id, *req.Status)
	if err != nil {
		return domain.ProductResponse{}, err
	}
	return toProductResponse(*product), nil
}
