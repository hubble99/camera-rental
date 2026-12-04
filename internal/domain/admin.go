package domain

import "context"

// ========== Response ==========

type UserCountResponse struct {
	TotalUsers int `json:"total_users" example:"25"`
}

type RevenueResponse struct {
	TotalRevenue      float64 `json:"total_revenue" example:"7500000"`
	TotalTransactions int     `json:"total_transactions" example:"12"`
}

// ========== Interface ==========

// AdminUsecase: laporan untuk admin. Datanya diambil dari UserRepository
// (jumlah user) dan PaymentRepository (revenue).
type AdminUsecase interface {
	CountUsers(ctx context.Context) (UserCountResponse, error)
	GetRevenue(ctx context.Context) (RevenueResponse, error)
}
