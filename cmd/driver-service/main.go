package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/internal/handler"
	"github.com/sefabzn/TaxiHub/internal/repository"
	"github.com/sefabzn/TaxiHub/internal/service"
	"github.com/sefabzn/TaxiHub/pkg/utils"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Gerçek projelerde bu URL environment variable'dan okunmalıdır fakat bu case study için manuel giriyoruz.
	// Docker ile çalışırken host "mongodb" olacak, şimdilik localhost.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Eğer Docker Compose ile çalıştıracaksan burası "mongodb://mongodb:27017" olmalı.
	// Local test için "mongodb://localhost:27017"
	mongoURI := os.Getenv("MONGO_URI")
	// docker-compose.ymldaki Environment Variable'dan oku, yoksa localhost kullan (Fallback)
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		logger.Error("Failed to create MongoDB client", "error", err)
		os.Exit(1)
	}

	if err := client.Ping(ctx, nil); err != nil {
		logger.Error("MongoDB'ye bağlanılamadı", "error", err)
		os.Exit(1)
	}
	logger.Info("MongoDB bağlantısı başarılı!")

	//  Veritabanı Seçimi
	db := client.Database("taxihub_db")

	// Dependency Injection (Katmanların Bağlanması)
	// Repo => Service => Handler
	var repo domain.DriverRepository = repository.NewMongoDriverRepository(db)
	var svc domain.DriverService = service.NewDriverService(repo, logger)

	// Echo Framework başlatma
	e := echo.New()

	// Validator setup
	e.Validator = utils.NewValidator()

	// Middleware'ler (Loglama ve Recover)
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Handler'ı başlatma ve Echo'ya route'ları ekleme
	handler.NewDriverHandler(e, svc, logger)

	// Driver service'i ayrı bir go routine'da başlatma
	go func() {
		logger.Info("Driver Service 4041 portunda başlatılıyor...")
		if err := e.Start(":4041"); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	// Sunucuyu "gracefully" şekilde kapatmak için
	// diğer bütün servislere  (mongodb vs.) mevcut işlemlerini bitirmesi için maksimum10 saniye bekliyoruz.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	ctxShutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := e.Shutdown(ctxShutdown); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	// Mongodbyi bağlantısını kapat
	if err := client.Disconnect(ctxShutdown); err != nil {
		logger.Error("Failed to disconnect from MongoDB", "error", err)
	} else {
		logger.Info("MongoDB connection closed")
	}

	logger.Info("Server exited properly")
}
