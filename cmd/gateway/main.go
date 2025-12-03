package main

import (
	"log"
	"net/url"
	"os"
	"time"

	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	// Temel Middleware'ler
	e.Use(middleware.Logger())  // İstekleri logla
	e.Use(middleware.Recover()) // Panikleri yakala ve servisi ayakta tut
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.PUT, echo.POST, echo.DELETE},
		AllowHeaders: []string{"Content-Type"},
	})) // Frontend bağlantısı için CORS

	// Her bir IP adresi için saniyede 20 istek limiti koyuyoruz.
	config := middleware.RateLimiterConfig{
		Skipper: middleware.DefaultSkipper,
		Store: middleware.NewRateLimiterMemoryStoreWithConfig(
			middleware.RateLimiterMemoryStoreConfig{Rate: 20, Burst: 5, ExpiresIn: 1 * time.Minute},
		),
		IdentifierExtractor: func(ctx echo.Context) (string, error) {
			return ctx.RealIP(), nil
		},
		ErrorHandler: func(context echo.Context, err error) error {
			return context.JSON(429, map[string]string{"error": "Too many requests. Please slow down."})
		},
		DenyHandler: func(context echo.Context, identifier string, err error) error {
			return context.JSON(429, map[string]string{"error": "Too many requests. Please slow down."})
		},
	}

	e.Use(middleware.RateLimiterWithConfig(config))

	// Docker Compose ile çalışırken burası "http://driver-service:4041" olacak.
	// Local test için "http://localhost:4041"
	driverServiceAddr := os.Getenv("DRIVER_SERVICE_URL")
	if driverServiceAddr == "" {
		driverServiceAddr = "http://localhost:8081"
	}
	driverServiceURL, err := url.Parse(driverServiceAddr)
	if err != nil {
		log.Fatal(err)
	}

	// Reverse Proxy Konfigürasyonu
	// "/drivers" ile başlayan tüm istekleri yakala ve sonrasinda Driver Service'e yönlendir.
	targets := []*middleware.ProxyTarget{
		{
			URL: driverServiceURL,
		},
	}

	// RoundRobinBalancer, birden fazla driver-service instance'ı olsaydı yükü dağıtırdı.
	// Şu an tek instance var ama yapı buna hazır.
	balancer := middleware.NewRoundRobinBalancer(targets)

	// Proxy Middleware'ini "/drivers" grubuna uygula
	// 4040 portuna yapılan istekler 4041 portunda çalışan servisimize yönlendirilecek
	g := e.Group("/drivers")

	g.Use(echojwt.WithConfig(echojwt.Config{
		SigningKey: []byte("mysupersecretsuperstrongsuperlongsecretkey"), //Key jwt HS256 algoritmasına uyacak uzunlukta oluşturuldu.
		//  İstek atılan client tarafında bu keye göre otomatik bir jwt oluşturuluyor ve authentication için kullanılıyor (bknz. Postman Authorization Header).
		//  Gerçek ortamlarda env'den okunmalı!
	}))

	g.Use(middleware.Proxy(balancer))
	log.Println("API Gateway 4040 portunda başlatılıyor...")
	if err := e.Start(":4040"); err != nil {
		log.Fatal(err)
	}
}
