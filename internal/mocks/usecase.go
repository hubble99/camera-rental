package mocks

import (
	"context"

	"camera-rental/internal/domain"

	"github.com/stretchr/testify/mock"
)

// Mock usecase dipakai di test HANDLER: handler diuji tanpa logika bisnis asli,
// cukup memastikan request → usecase → status code & JSON response sudah benar.

var (
	_ domain.UserUsecase    = (*UserUsecase)(nil)
	_ domain.BookingUsecase = (*BookingUsecase)(nil)
	_ domain.PaymentUsecase = (*PaymentUsecase)(nil)
)

// ========== UserUsecase ==========

type UserUsecase struct{ mock.Mock }

func (m *UserUsecase) Register(ctx context.Context, req domain.RegisterRequest) (domain.UserResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(domain.UserResponse), args.Error(1)
}

func (m *UserUsecase) Login(ctx context.Context, req domain.LoginRequest) (domain.LoginResponse, error) {
	args := m.Called(ctx, req)
	return args.Get(0).(domain.LoginResponse), args.Error(1)
}

func (m *UserUsecase) GetProfile(ctx context.Context, userID int) (domain.UserResponse, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(domain.UserResponse), args.Error(1)
}

func (m *UserUsecase) UpdateProfile(ctx context.Context, userID int, req domain.UpdateProfileRequest) (domain.UserResponse, error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(domain.UserResponse), args.Error(1)
}

func (m *UserUsecase) TopUp(ctx context.Context, userID int, req domain.TopUpRequest) (domain.UserResponse, error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(domain.UserResponse), args.Error(1)
}

func (m *UserUsecase) DeleteAccount(ctx context.Context, userID int) error {
	return m.Called(ctx, userID).Error(0)
}

// ========== BookingUsecase ==========

type BookingUsecase struct{ mock.Mock }

func (m *BookingUsecase) Create(ctx context.Context, userID int, req domain.CreateBookingRequest) (domain.BookingResponse, error) {
	args := m.Called(ctx, userID, req)
	return args.Get(0).(domain.BookingResponse), args.Error(1)
}

func (m *BookingUsecase) GetMyBookings(ctx context.Context, userID int) ([]domain.BookingResponse, error) {
	args := m.Called(ctx, userID)
	bookings, _ := args.Get(0).([]domain.BookingResponse)
	return bookings, args.Error(1)
}

// ========== PaymentUsecase ==========

type PaymentUsecase struct{ mock.Mock }

func (m *PaymentUsecase) Pay(ctx context.Context, userID, bookingID int, req domain.PayRequest) (domain.PaymentResponse, error) {
	args := m.Called(ctx, userID, bookingID, req)
	return args.Get(0).(domain.PaymentResponse), args.Error(1)
}
