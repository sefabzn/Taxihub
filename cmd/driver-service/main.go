package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/internal/handler"
	"github.com/sefabzn/TaxiHub/internal/repository"
	"github.com/sefabzn/TaxiHub/internal/service"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Gerçek projelerde bu URL environment variable'dan (pkg/config) okunmalıdır fakat bu case study için manuel giriyoruz.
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

	// Middleware'ler (Loglama ve Recover)
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Handler'ı başlatma ve Echo'ya route'ları ekleme
	handler.NewDriverHandler(e, svc, logger)

	logger.Info("Driver Service 4041 portunda başlatılıyor...")
	if err := e.Start(":4041"); err != nil {
		logger.Error("Failed to start server", "error", err)
		os.Exit(1)
	}
}
