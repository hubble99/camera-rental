package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"camera-rental/internal/domain"
)

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

// FindAll mengambil semua produk, termasuk yang unavailable (status ikut dikirim).
//
// package dan description boleh NULL di DB. NULL tidak bisa di-Scan ke string Go,
// jadi COALESCE mengubah NULL menjadi string kosong sebelum dikirim ke Go.
func (r *productRepository) FindAll(ctx context.Context) ([]domain.Product, error) {
	query := `
		SELECT id, name, COALESCE(package, ''), rate, status, COALESCE(description, '')
		FROM products
		ORDER BY id`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("find all products: %w", err)
	}
	defer rows.Close()

	// make(..., 0) supaya hasil kosong jadi [] di JSON, bukan null
	products := make([]domain.Product, 0)
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Package, &p.Rate, &p.Status, &p.Description); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}
	// error yang terjadi di tengah iterasi baru ketahuan lewat rows.Err()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *productRepository) FindByID(ctx context.Context, id int) (*domain.Product, error) {
	query := `
		SELECT id, name, COALESCE(package, ''), rate, status, COALESCE(description, '')
		FROM products
		WHERE id = $1`

	var p domain.Product
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.Name, &p.Package, &p.Rate, &p.Status, &p.Description,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find product by id: %w", err)
	}

	return &p, nil
}

// Create menyimpan produk baru. NULLIF mengubah string kosong menjadi NULL,
// supaya kolom opsional yang tidak diisi tetap NULL di DB (bukan string kosong).
// status tidak di-insert → DEFAULT TRUE (available).
func (r *productRepository) Create(ctx context.Context, product *domain.Product) error {
	query := `
		INSERT INTO products (name, package, rate, description)
		VALUES ($1, NULLIF($2, ''), $3, NULLIF($4, ''))
		RETURNING id, status`

	err := r.db.QueryRowContext(ctx, query,
		product.Name, product.Package, product.Rate, product.Description,
	).Scan(&product.ID, &product.Status)
	if err != nil {
		return fmt.Errorf("insert product: %w", err)
	}

	return nil
}

// UpdateStatus mengubah status produk dan mengembalikan data terbaru.
func (r *productRepository) UpdateStatus(ctx context.Context, id int, status bool) (*domain.Product, error) {
	query := `
		UPDATE products
		SET status = $1
		WHERE id = $2
		RETURNING id, name, COALESCE(package, ''), rate, status, COALESCE(description, '')`

	var p domain.Product
	err := r.db.QueryRowContext(ctx, query, status, id).Scan(
		&p.ID, &p.Name, &p.Package, &p.Rate, &p.Status, &p.Description,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update product status: %w", err)
	}

	return &p, nil
}
