package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// Token yanıtı için struct
type LoginResponse struct {
	Token string `json:"token"`
}

func main() {
	e := echo.New()

	// Temel Middleware'ler
	e.Use(middleware.Logger())  // İstekleri logla
	e.Use(middleware.Recover()) // Panikleri yakala ve servisi ayakta tut
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{echo.GET, echo.PUT, echo.POST, echo.DELETE},
		AllowHeaders: []string{"Origin, Content-Type, Accept, Authorization"},
	})) // Frontend bağlantısı için CORS
	//JWT authorization özellikle swagger clienti için
	// işimiz kolaylaşsın diye mock bir login işlemiyle hallediliyor
	e.GET("/auth/token", func(c echo.Context) error {
		// Token oluştur
		token := jwt.New(jwt.SigningMethodHS256)

		// Claim'leri (Payload) ayarla
		claims := token.Claims.(jwt.MapClaims)
		claims["name"] = "BiTaksi Developer"
		claims["admin"] = true
		claims["exp"] = time.Now().Add(time.Hour * 72).Unix() // 3 Gün geçerli

		t, err := token.SignedString([]byte("mysupersecretsuperstrongsuperlongsecretkey"))
		if err != nil {
			return err
		}

		return c.JSON(http.StatusOK, LoginResponse{Token: t})
	})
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
		driverServiceAddr = "http://localhost:4041"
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
