package service

import (
	"context"
	"log/slog"
	"math"
	"sort"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/sefabzn/TaxiHub/internal/domain"
)

type driverService struct {
	repo     domain.DriverRepository
	validate *validator.Validate
	logger   *slog.Logger
}

func NewDriverService(repo domain.DriverRepository, logger *slog.Logger) domain.DriverService {
	return &driverService{
		repo:     repo,
		validate: validator.New(),
		logger:   logger,
	}
}

func (s *driverService) RegisterDriver(ctx context.Context, driver *domain.Driver) (string, error) {
	if err := s.validate.Struct(driver); err != nil {
		s.logger.Warn("Driver validation failed", "error", err, "driver", driver)
		return "Error registering the driver", err
	}

	id, err := s.repo.Create(ctx, driver)
	if err != nil {
		s.logger.Error("Failed to create driver", "error", err)
		return "", err
	}
	s.logger.Info("Driver registered successfully", "id", id)
	return id, nil
}

func (s *driverService) UpdateDriver(ctx context.Context, id string, driver *domain.Driver) error {
	// Güncellenecek alanları tutacak map
	updates := map[string]interface{}{
		"updatedAt": time.Now(),
	}

	//String alanları kontrol et (Boş değilse güncelleme listesine ekle)
	if driver.FirstName != "" {
		updates["firstName"] = driver.FirstName
	}
	if driver.LastName != "" {
		updates["lastName"] = driver.LastName
	}
	if driver.Plate != "" {
		updates["plate"] = driver.Plate
	}
	if driver.TaxiType != "" {
		updates["taxiType"] = driver.TaxiType
	}
	if driver.CarBrand != "" {
		updates["carBrand"] = driver.CarBrand
	}
	if driver.CarModel != "" {
		updates["carModel"] = driver.CarModel
	}

	if driver.Location.Lat != 0 {
		updates["location.lat"] = driver.Location.Lat
	}
	if driver.Location.Lon != 0 {
		updates["location.lon"] = driver.Location.Lon
	}

	//  Eğer sadece updatedAt dışında güncellenecek veri yoksa veritabanına gitme (Optimizasyon)
	if len(updates) == 1 {
		return nil
	}

	return s.repo.Update(ctx, id, updates)
}

// UpdateDriverLocation sadece lokasyon güncellemek için özel metod
func (s *driverService) UpdateDriverLocation(ctx context.Context, id string, lat, lon float64) error {
	updates := map[string]interface{}{
		"location.lat": lat,
		"location.lon": lon,
	}
	return s.repo.Update(ctx, id, updates)
}

func (s *driverService) ListDrivers(ctx context.Context, page, pageSize int) ([]domain.Driver, error) {
	if page < 1 {
		page = 1 // default sayfa sayısını 1 olarak seçtik
	}
	if pageSize < 1 {
		pageSize = 10 //default sayfa boyutunu 10 eleman olarak kullanıyoruz
	}
	return s.repo.List(ctx, page, pageSize)
}

// FindNearbyDrivers: 6km yarıçapındaki araçları bulur ve yakindan uzağa sıralar.
func (s *driverService) FindNearbyDrivers(ctx context.Context, lat, lon float64, taxiType string) ([]domain.DriverNearbyResult, error) {
	// veritabanından olası adayları çek (Varsa tip filtresiyle)
	candidates, err := s.repo.FindNearby(ctx, lat, lon, taxiType)
	if err != nil {
		return nil, err
	}

	var results []domain.DriverNearbyResult
	const searchRadiusKm = 6.0

	for _, driver := range candidates {
		//Haversine formülü ile mesafeyi hesapla
		dist := haversine(lat, lon, driver.Location.Lat, driver.Location.Lon)

		//  Yarıçap içindeyse listeye ekle
		if dist <= searchRadiusKm {
			results = append(results, domain.DriverNearbyResult{
				FirstName:  driver.FirstName,
				LastName:   driver.LastName,
				Plate:      driver.Plate,
				DistanceKm: toFixed(dist, 2), // Virgülden sonra 2 hane
			})
		}
	}

	// 4. Yakından uzağa sırala
	sort.Slice(results, func(i, j int) bool {
		return results[i].DistanceKm < results[j].DistanceKm
	})

	return results, nil
}

// haversine ile iki nokta arasındaki mesafeyi km cinsinden hesaplıyoruz.
func haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const EarthRadius = 6371.0 // Dünya yarıçapı (km)

	// Dereceyi radyana çevir
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)

	lat1Rad := lat1 * (math.Pi / 180.0)
	lat2Rad := lat2 * (math.Pi / 180.0)

	// Formül
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLon/2)*math.Sin(dLon/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return EarthRadius * c
}

// float sayıyı istenen basamakta yuvarlamak için yardımcı metod
func toFixed(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return math.Round(num*output) / output
}
