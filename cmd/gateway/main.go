package main

import (
	"log"
	"net/url"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	e := echo.New()

	// Temel Middleware'ler
	e.Use(middleware.Logger())  // İstekleri logla
	e.Use(middleware.Recover()) // Panikleri yakala ve servisi ayakta tut
	e.Use(middleware.CORS())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.PUT, echo.POST, echo.DELETE},
		AllowHeaders: []string{"Content-Type"},
	})) // Frontend bağlantısı için CORS

	// Docker Compose ile çalışırken burası "http://driver-service:4041" olacak.
	// Local test için "http://localhost:4041"
	driverServiceURL, err := url.Parse("http://localhost:4041")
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
	// İstemci: http://localhost:4040/drivers -> Gateway -> http://localhost:4041/drivers
	e.Group("/drivers", middleware.Proxy(balancer))

	log.Println("API Gateway 4040 portunda başlatılıyor...")
	if err := e.Start(":4040"); err != nil {
		log.Fatal(err)
	}
}
