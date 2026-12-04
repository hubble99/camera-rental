package usecase

import (
	"context"

	"camera-rental/internal/domain"
)

type adminUsecase struct {
	userRepo    domain.UserRepository
	paymentRepo domain.PaymentRepository
}

func NewAdminUsecase(userRepo domain.UserRepository, paymentRepo domain.PaymentRepository) domain.AdminUsecase {
	return &adminUsecase{userRepo: userRepo, paymentRepo: paymentRepo}
}

// CountUsers menghitung user biasa (admin tidak ikut dihitung).
func (u *adminUsecase) CountUsers(ctx context.Context) (domain.UserCountResponse, error) {
	total, err := u.userRepo.CountByRole(ctx, domain.RoleUser)
	if err != nil {
		return domain.UserCountResponse{}, err
	}
	return domain.UserCountResponse{TotalUsers: total}, nil
}

// GetRevenue menjumlahkan semua pembayaran yang berhasil (wallet + transfer).
func (u *adminUsecase) GetRevenue(ctx context.Context) (domain.RevenueResponse, error) {
	total, count, err := u.paymentRepo.TotalRevenue(ctx)
	if err != nil {
		return domain.RevenueResponse{}, err
	}
	return domain.RevenueResponse{TotalRevenue: total, TotalTransactions: count}, nil
}
