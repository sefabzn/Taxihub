package service_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/sefabzn/TaxiHub/internal/domain"
	"github.com/sefabzn/TaxiHub/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- MOCK REPOSITORY ---
type MockDriverRepo struct {
	mock.Mock
}

//domain.DriverRepository interfaceini implemente etmesi için mock metodları tanımlıyoruz

func (m *MockDriverRepo) Create(ctx context.Context, d *domain.Driver) (string, error) {
	args := m.Called(ctx, d)
	return args.String(0), args.Error(1)
}

func (m *MockDriverRepo) FindNearby(ctx context.Context, lat, lon float64, taxiType string) ([]domain.Driver, error) {
	args := m.Called(ctx, lat, lon, taxiType)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Driver), args.Error(1)
}

func (m *MockDriverRepo) Update(ctx context.Context, id string, updates map[string]interface{}) error {
	args := m.Called(ctx, id, updates)
	return args.Error(0)
}

func (m *MockDriverRepo) List(ctx context.Context, page, pageSize int) ([]domain.Driver, error) {
	args := m.Called(ctx, page, pageSize)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Driver), args.Error(1)
}

// --- UNIT TESTLER ---

func TestRegisterDriver_Success(t *testing.T) {
	mockRepo := new(MockDriverRepo)
	svc := service.NewDriverService(mockRepo, slog.Default())

	newDriver := &domain.Driver{
		FirstName: "Sefa",
		LastName:  "Bazan",
		Plate:     "34TAC123",
		Location:  domain.Location{Lat: 41.0082, Lon: 28.9784},
	}

	ctx := context.Background()

	// Beklenti: Create çağrıldığında "generated-id-123" ve nil (hata yok) dön
	mockRepo.On("Create", mock.Anything, newDriver).Return("generated-id-123", nil)

	id, err := svc.RegisterDriver(ctx, newDriver)

	assert.NoError(t, err)
	assert.Equal(t, "generated-id-123", id)
	mockRepo.AssertExpectations(t)
}

func TestRegisterDriver_ValidationErrors(t *testing.T) {
	mockRepo := new(MockDriverRepo)
	svc := service.NewDriverService(mockRepo, slog.Default())
	ctx := context.Background()

	tests := []struct {
		name    string
		driver  *domain.Driver
		wantErr bool
	}{
		{
			name: "FirstName boş",
			driver: &domain.Driver{
				LastName: "Bazan",
				Plate:    "34TAC123",
				Location: domain.Location{Lat: 41.0, Lon: 29.0},
			},
			wantErr: true,
		},
		{
			name: "Plaka Boş",
			driver: &domain.Driver{
				FirstName: "Sefa",
				LastName:  "Bazan",
				Location:  domain.Location{Lat: 41.0, Lon: 29.0},
			},
			wantErr: true,
		},
		{
			name: "Koordinat yanlış",
			driver: &domain.Driver{
				FirstName: "Sefa",
				LastName:  "Bazan",
				Plate:     "34TAC123",
				Location:  domain.Location{Lat: 100.0, Lon: 29.0},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.RegisterDriver(ctx, tt.driver)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// FindNearbyDrivers mantığını test ediyoruz (Sıralama ve Filtreleme)
func TestFindNearbyDrivers_Logic(t *testing.T) {
	mockRepo := new(MockDriverRepo)
	svc := service.NewDriverService(mockRepo, slog.Default())
	ctx := context.Background()

	myLat, myLon := 41.0600, 29.0000

	// Repo'dan dönecek ham veriler (Database sonucu)
	// Not: Uzaklıkları service katmanı hesaplayacak.
	mockDrivers := []domain.Driver{
		{
			FirstName: "Uzak Şoför",
			Location:  domain.Location{Lat: 41.2000, Lon: 29.0000}, //  uzak (> 15km)
		},
		{
			FirstName: "Yakın Şoför 1",
			Plate:     "34YKN01",
			Location:  domain.Location{Lat: 41.0610, Lon: 29.0010}, //  yakın (~100-200m)
		},
		{
			FirstName: "Orta Şoför 2",
			Plate:     "34ORT02",
			Location:  domain.Location{Lat: 41.0800, Lon: 29.0000}, // orta mesafe (~2.2km)
		},
	}

	// Mock Kurulumu: Repo, mesafe hesabı yapmadan sadece adayları döner.
	mockRepo.On("FindNearby", ctx, myLat, myLon, "sari").Return(mockDrivers, nil)

	results, err := svc.FindNearbyDrivers(ctx, myLat, myLon, "sari")

	// Assert
	assert.NoError(t, err)

	// KONTROL 1: "Uzak Şoför" filtrelendi mi? (6km sınırı)
	// Listede 2 kişi kalmalı (Yakın ve orta mesafe)
	assert.Len(t, results, 2)

	// KONTROL 2: Sıralama doğru mu? (En yakın en üstte olmalı)
	assert.Equal(t, "Yakın Şoför 1", results[0].FirstName)
	assert.Equal(t, "Orta Şoför 2", results[1].FirstName)

	assert.Greater(t, results[1].DistanceKm, results[0].DistanceKm)

	mockRepo.AssertExpectations(t)
}
