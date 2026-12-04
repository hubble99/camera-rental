// Test handler: menguji ENDPOINT (routing, binding JSON, token, status code, bentuk response)
// dengan usecase palsu. Logika bisnis sudah diuji terpisah di package usecase.
package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"camera-rental/internal/domain"
	"camera-rental/internal/handler"
	"camera-rental/internal/helper"
	"camera-rental/internal/middleware"
	"camera-rental/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret"

// testApp: router Gin sungguhan + usecase palsu.
type testApp struct {
	router    *gin.Engine
	userUC    *mocks.UserUsecase
	bookingUC *mocks.BookingUsecase
	paymentUC *mocks.PaymentUsecase
}

// newTestApp menyusun route yang sama seperti cmd/main.go untuk endpoint yang diuji.
func newTestApp() *testApp {
	gin.SetMode(gin.TestMode) // matikan log Gin supaya output test bersih

	app := &testApp{
		userUC:    new(mocks.UserUsecase),
		bookingUC: new(mocks.BookingUsecase),
		paymentUC: new(mocks.PaymentUsecase),
	}
	userHandler := handler.NewUserHandler(app.userUC)
	bookingHandler := handler.NewBookingHandler(app.bookingUC, app.paymentUC)

	r := gin.New()
	api := r.Group("/api")
	api.POST("/users/register", userHandler.Register)
	api.POST("/users/login", userHandler.Login)

	// middleware JWT ASLI dipakai, jadi test juga membuktikan token terbaca dengan benar
	auth := api.Group("", middleware.JWTAuth(testSecret))
	auth.POST("/users/topup", userHandler.TopUp)
	auth.DELETE("/users/me", userHandler.DeleteMe)
	auth.POST("/bookings", bookingHandler.Create)
	auth.POST("/bookings/:id/pay", bookingHandler.Pay)

	app.router = r
	return app
}

// userToken membuat token valid untuk user id 1.
func userToken(t *testing.T) string {
	t.Helper()
	token, err := helper.GenerateToken(1, "budi@example.com", domain.RoleUser, testSecret, time.Hour)
	require.NoError(t, err)
	return token
}

// do mengirim request palsu ke router (tanpa menjalankan server) dan mengembalikan rekaman response.
// body sengaja berupa string mentah supaya bisa menguji JSON yang rusak.
func (app *testApp) do(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	app.router.ServeHTTP(w, req)
	return w
}

// message mengambil field "message" dari response JSON.
func message(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var res domain.MessageResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res.Message
}

// ==================== POST /users/register ====================

func TestRegisterHandler(t *testing.T) {
	validBody := `{"full_name":"Budi","email":"budi@example.com","password":"password123"}`
	validReq := domain.RegisterRequest{FullName: "Budi", Email: "budi@example.com", Password: "password123"}

	t.Run("201 sukses", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("Register", mock.Anything, validReq).
			Return(domain.UserResponse{ID: 2, Email: "budi@example.com", FullName: "Budi", Role: domain.RoleUser}, nil)

		w := app.do(http.MethodPost, "/api/users/register", validBody, "")

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"role":"user"`)
		assert.NotContains(t, w.Body.String(), "password") // password tidak boleh bocor ke response
	})

	t.Run("400 email tidak valid, usecase tidak dipanggil", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/users/register", `{"full_name":"Budi","email":"bukan-email","password":"password123"}`, "")

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.userUC.AssertNotCalled(t, "Register", mock.Anything, mock.Anything)
	})

	t.Run("409 email sudah terdaftar", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("Register", mock.Anything, validReq).Return(domain.UserResponse{}, domain.ErrEmailExists)

		w := app.do(http.MethodPost, "/api/users/register", validBody, "")

		assert.Equal(t, http.StatusConflict, w.Code)
		assert.Equal(t, domain.ErrEmailExists.Error(), message(t, w))
	})

	t.Run("500 error tak terduga: detail tidak dikirim ke client", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("Register", mock.Anything, validReq).
			Return(domain.UserResponse{}, errors.New("insert user: pq password=rahasia"))

		w := app.do(http.MethodPost, "/api/users/register", validBody, "")

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		assert.Equal(t, "terjadi kesalahan pada server", message(t, w))
	})
}

// ==================== POST /users/login ====================

func TestLoginHandler(t *testing.T) {
	t.Run("200 sukses mengembalikan token", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("Login", mock.Anything, domain.LoginRequest{Email: "budi@example.com", Password: "password123"}).
			Return(domain.LoginResponse{Token: "token-palsu"}, nil)

		w := app.do(http.MethodPost, "/api/users/login", `{"email":"budi@example.com","password":"password123"}`, "")

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"token":"token-palsu"`)
	})

	t.Run("401 kredensial salah", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("Login", mock.Anything, mock.Anything).Return(domain.LoginResponse{}, domain.ErrInvalidCredentials)

		w := app.do(http.MethodPost, "/api/users/login", `{"email":"budi@example.com","password":"salah123"}`, "")

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("400 password tidak dikirim", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/users/login", `{"email":"budi@example.com"}`, "")

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.userUC.AssertNotCalled(t, "Login", mock.Anything, mock.Anything)
	})
}

// ==================== POST /users/topup ====================

func TestTopUpHandler(t *testing.T) {
	t.Run("401 tanpa token", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/users/topup", `{"amount":50000}`, "")

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		app.userUC.AssertNotCalled(t, "TopUp", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("400 amount 0 ditolak binding", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/users/topup", `{"amount":0}`, userToken(t))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.userUC.AssertNotCalled(t, "TopUp", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("200 sukses, user id diambil dari token", func(t *testing.T) {
		app := newTestApp()
		// userID 1 berasal dari token, BUKAN dari body → user tidak bisa top up akun orang lain
		app.userUC.On("TopUp", mock.Anything, 1, domain.TopUpRequest{Amount: 50000}).
			Return(domain.UserResponse{ID: 1, Wallet: 50000}, nil)

		w := app.do(http.MethodPost, "/api/users/topup", `{"amount":50000}`, userToken(t))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"wallet":50000`)
		app.userUC.AssertExpectations(t)
	})
}

// ==================== POST /bookings ====================

func TestCreateBookingHandler(t *testing.T) {
	body := `{"product_id":3,"start_date":"2026-12-10","end_date":"2026-12-12"}`
	req := domain.CreateBookingRequest{ProductID: 3, StartDate: "2026-12-10", EndDate: "2026-12-12"}

	t.Run("201 sukses", func(t *testing.T) {
		app := newTestApp()
		app.bookingUC.On("Create", mock.Anything, 1, req).Return(domain.BookingResponse{
			ID: 10, BookingCode: "BK20261204-ABC123", TotalPrice: 300000, BookingStatus: domain.BookingStatusPending,
			ExpiresAt: "2026-12-04 10:30:00",
		}, nil)

		w := app.do(http.MethodPost, "/api/bookings", body, userToken(t))

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"booking_status":"pending"`)
	})

	// table-driven: error dari usecase → status code yang diharapkan
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"400 tanggal di masa lalu", domain.ErrStartDateInPast, http.StatusBadRequest},
		{"400 format tanggal salah", domain.ErrInvalidDateFormat, http.StatusBadRequest},
		{"404 produk tidak ditemukan", domain.ErrProductNotFound, http.StatusNotFound},
		{"409 produk tidak tersedia", domain.ErrProductUnavailable, http.StatusConflict},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			app.bookingUC.On("Create", mock.Anything, 1, req).Return(domain.BookingResponse{}, tt.err)

			w := app.do(http.MethodPost, "/api/bookings", body, userToken(t))

			assert.Equal(t, tt.want, w.Code)
			assert.Equal(t, tt.err.Error(), message(t, w))
		})
	}

	t.Run("400 product_id tidak dikirim", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/bookings", `{"start_date":"2026-12-10","end_date":"2026-12-12"}`, userToken(t))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.bookingUC.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	})
}

// ==================== POST /bookings/:id/pay ====================

func TestPayHandler(t *testing.T) {
	walletReq := domain.PayRequest{PaymentMethod: domain.PaymentMethodWallet}

	t.Run("201 sukses", func(t *testing.T) {
		app := newTestApp()
		app.paymentUC.On("Pay", mock.Anything, 1, 10, walletReq).Return(domain.PaymentResponse{
			ID: 99, BookingID: 10, Amount: 300000, PaymentMethod: domain.PaymentMethodWallet, PaymentStatus: domain.PaymentStatusPaid,
		}, nil)

		w := app.do(http.MethodPost, "/api/bookings/10/pay", `{"payment_method":"wallet"}`, userToken(t))

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), `"payment_status":"paid"`)
		app.paymentUC.AssertExpectations(t)
	})

	tests := []struct {
		name string
		err  error
		want int
	}{
		{"409 sudah dibayar (double pay)", domain.ErrBookingAlreadyPaid, http.StatusConflict},
		{"409 produk sudah disewa orang lain", domain.ErrProductUnavailable, http.StatusConflict},
		{"400 booking expired", domain.ErrBookingExpired, http.StatusBadRequest},
		{"400 saldo tidak cukup", domain.ErrInsufficientBalance, http.StatusBadRequest},
		{"404 booking tidak ditemukan / milik orang lain", domain.ErrBookingNotFound, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			app.paymentUC.On("Pay", mock.Anything, 1, 10, walletReq).Return(domain.PaymentResponse{}, tt.err)

			w := app.do(http.MethodPost, "/api/bookings/10/pay", `{"payment_method":"wallet"}`, userToken(t))

			assert.Equal(t, tt.want, w.Code)
			assert.Equal(t, tt.err.Error(), message(t, w))
		})
	}

	t.Run("400 id bukan angka", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/bookings/abc/pay", `{"payment_method":"wallet"}`, userToken(t))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.paymentUC.AssertNotCalled(t, "Pay", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("400 payment_method tidak dikenal", func(t *testing.T) {
		app := newTestApp()

		w := app.do(http.MethodPost, "/api/bookings/10/pay", `{"payment_method":"cash"}`, userToken(t))

		assert.Equal(t, http.StatusBadRequest, w.Code)
		app.paymentUC.AssertNotCalled(t, "Pay", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}

// ==================== DELETE /users/me ====================

func TestDeleteMeHandler(t *testing.T) {
	t.Run("200 sukses, id diambil dari token", func(t *testing.T) {
		app := newTestApp()
		app.userUC.On("DeleteAccount", mock.Anything, 1).Return(nil)

		w := app.do(http.MethodDelete, "/api/users/me", "", userToken(t))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "akun berhasil dihapus", message(t, w))
		app.userUC.AssertExpectations(t)
	})

	tests := []struct {
		name string
		err  error
		want int
	}{
		{"409 sudah punya histori booking", domain.ErrUserHasBookings, http.StatusConflict},
		{"403 akun admin", domain.ErrAdminCannotDelete, http.StatusForbidden},
		{"404 akun sudah terhapus", domain.ErrUserNotFound, http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := newTestApp()
			app.userUC.On("DeleteAccount", mock.Anything, 1).Return(tt.err)

			w := app.do(http.MethodDelete, "/api/users/me", "", userToken(t))

			assert.Equal(t, tt.want, w.Code)
			assert.Equal(t, tt.err.Error(), message(t, w))
		})
	}
}
