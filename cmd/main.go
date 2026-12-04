package main

import (
	"log"
	"net/http"

	_ "camera-rental/docs"
	"camera-rental/internal/config"
	"camera-rental/internal/domain"
	"camera-rental/internal/handler"
	"camera-rental/internal/middleware"
	"camera-rental/internal/repository"
	"camera-rental/internal/usecase"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title						Camera Rental API
// @version						1.0
// @description					REST API untuk aplikasi rental kamera
// @BasePath					/api
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
func main() {
	config.LoadEnv()

	jwtSecret := config.GetEnv("JWT_SECRET")

	db := config.InitDB()
	defer db.Close()

	// repository
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	emailSender := repository.NewEmailSender(
		config.GetEnv("SMTP_HOST"),
		config.GetEnv("SMTP_PORT"),
		config.GetEnv("SMTP_EMAIL"),
		config.GetEnv("SMTP_PASSWORD"),
	)

	// usecase
	userUC := usecase.NewUserUsecase(userRepo, emailSender, jwtSecret)
	productUC := usecase.NewProductUsecase(productRepo)
	bookingUC := usecase.NewBookingUsecase(bookingRepo, productRepo, config.GetEnvInt("BOOKING_EXPIRY_MINUTES", 30))
	paymentUC := usecase.NewPaymentUsecase(paymentRepo)
	adminUC := usecase.NewAdminUsecase(userRepo, paymentRepo)

	// handler
	userHandler := handler.NewUserHandler(userUC)
	productHandler := handler.NewProductHandler(productUC)
	bookingHandler := handler.NewBookingHandler(bookingUC, paymentUC)
	adminHandler := handler.NewAdminHandler(adminUC)

	r := gin.Default()

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, domain.MessageResponse{Message: "ok"})
	})
	api.POST("/users/register", userHandler.Register)
	api.POST("/users/login", userHandler.Login)

	// wajib login (user & admin)
	auth := api.Group("", middleware.JWTAuth(jwtSecret))
	auth.GET("/users/me", userHandler.Me)
	auth.PUT("/users/me", userHandler.UpdateProfile)
	auth.DELETE("/users/me", userHandler.DeleteMe)
	auth.POST("/users/topup", userHandler.TopUp)
	auth.GET("/products", productHandler.GetAll)
	auth.GET("/products/:id", productHandler.GetByID)
	auth.POST("/bookings", bookingHandler.Create)
	auth.GET("/bookings", bookingHandler.GetMine)
	auth.POST("/bookings/:id/pay", bookingHandler.Pay)

	// wajib login + role admin (403 kalau bukan admin)
	admin := auth.Group("/admin", middleware.AdminOnly())
	admin.POST("/products", productHandler.Create)
	admin.PUT("/products/:id/status", productHandler.UpdateStatus)
	admin.GET("/users/count", adminHandler.CountUsers)
	admin.GET("/revenue", adminHandler.Revenue)

	if err := r.Run(":" + config.GetEnv("PORT")); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
