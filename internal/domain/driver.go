package domain

import (
	"context"
	"time"
)

type Location struct {
	Lat float64 `bson:"lat" json:"lat" validate:"min=-90,max=90"`
	Lon float64 `bson:"lon" json:"lon" validate:"min=-180,max=180"`
}

// Bson tagleri MongoDB, Json tagleri ise API response/request
type Driver struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	FirstName string    `bson:"firstName" json:"firstName" validate:"required"`
	LastName  string    `bson:"lastName" json:"lastName" validate:"required"`
	Plate     string    `bson:"plate" json:"plate" validate:"required"`
	TaxiType  string    `bson:"taxiType" json:"taxiType"`
	CarBrand  string    `bson:"carBrand" json:"carBrand"`
	CarModel  string    `bson:"carModel" json:"carModel"`
	Location  Location  `bson:"location" json:"location"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}

// DriverNearbyResult, yakındaki taksileri listelerken döneceğimiz özel struct.
type DriverNearbyResult struct {
	FirstName  string  `json:"firstName"`
	LastName   string  `json:"lastName"`
	Plate      string  `json:"plate"`
	DistanceKm float64 `json:"distanceKm"`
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
