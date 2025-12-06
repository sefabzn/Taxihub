package dto

import "time"

// LocationRequest represents location data in requests
type LocationRequest struct {
	Lat float64 `json:"lat" validate:"min=-90,max=90"`
	Lon float64 `json:"lon" validate:"min=-180,max=180"`
}

// CreateDriverRequest represents payload for driver registration
type CreateDriverRequest struct {
	FirstName string          `json:"firstName" validate:"required"`
	LastName  string          `json:"lastName" validate:"required"`
	Plate     string          `json:"plate" validate:"required"`
	TaxiType  string          `json:"taxiType"`
	CarBrand  string          `json:"carBrand"`
	CarModel  string          `json:"carModel"`
	Location  LocationRequest `json:"location"`
}

// UpdateDriverRequest represents payload for driver update
type UpdateDriverRequest struct {
	FirstName string          `json:"firstName"`
	LastName  string          `json:"lastName"`
	Plate     string          `json:"plate"`
	TaxiType  string          `json:"taxiType"`
	CarBrand  string          `json:"carBrand"`
	CarModel  string          `json:"carModel"`
	Location  LocationRequest `json:"location"`
}

// DriverResponse represents the driver data sent back to client
type DriverResponse struct {
	ID        string          `json:"id"`
	FirstName string          `json:"firstName"`
	LastName  string          `json:"lastName"`
	Plate     string          `json:"plate"`
	TaxiType  string          `json:"taxiType"`
	CarBrand  string          `json:"carBrand"`
	CarModel  string          `json:"carModel"`
	Location  LocationRequest `json:"location"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

// NearbyDriverResponse represents the condensed driver info for nearby search
type NearbyDriverResponse struct {
	FirstName  string  `json:"firstName"`
	LastName   string  `json:"lastName"`
	Plate      string  `json:"plate"`
	DistanceKm float64 `json:"distanceKm"`
}
