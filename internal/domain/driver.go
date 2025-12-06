package domain

import (
	"context"
	"time"
)

type Location struct {
	Lat float64 `bson:"lat" validate:"min=-90,max=90"`
	Lon float64 `bson:"lon" validate:"min=-180,max=180"`
}

// Bson tagleri MongoDB, Json tagleri ise API response/request
type Driver struct {
	ID        string    `bson:"_id,omitempty"`
	FirstName string    `bson:"firstName" validate:"required"`
	LastName  string    `bson:"lastName" validate:"required"`
	Plate     string    `bson:"plate" validate:"required"`
	TaxiType  string    `bson:"taxiType"`
	CarBrand  string    `bson:"carBrand"`
	CarModel  string    `bson:"carModel"`
	Location  Location  `bson:"location"`
	CreatedAt time.Time `bson:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt"`
}

// DriverNearbyResult, yakındaki taksileri listelerken döneceğimiz özel struct.
type DriverNearbyResult struct {
	FirstName  string
	LastName   string
	Plate      string
	DistanceKm float64
}

// veri erişim katmanının metodları
type DriverRepository interface {
	Create(ctx context.Context, driver *Driver) (string, error)
	Update(ctx context.Context, id string, updates map[string]interface{}) error
	List(ctx context.Context, page, pageSize int) ([]Driver, error)
	FindNearby(ctx context.Context, lat, lon float64, taxiType string) ([]Driver, error)
}

// service katmanının kullanacağı metodlar
type DriverService interface {
	RegisterDriver(ctx context.Context, driver *Driver) (string, error)
	UpdateDriverLocation(ctx context.Context, id string, lat, lon float64) error
	UpdateDriver(ctx context.Context, id string, driver *Driver) error
	ListDrivers(ctx context.Context, page, pageSize int) ([]Driver, error)
	FindNearbyDrivers(ctx context.Context, lat, lon float64, taxiType string) ([]DriverNearbyResult, error)
}
