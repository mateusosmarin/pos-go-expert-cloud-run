package weather

import (
	"context"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
)

type PostalCodeProvider interface {
	FindAddress(ctx context.Context, postalCode location.PostalCode) (location.Address, error)
}

type GeocodingProvider interface {
	Geocode(ctx context.Context, address location.Address) (location.Coordinates, error)
}

type WeatherProvider interface {
	CurrentTemperature(ctx context.Context, coordinates location.Coordinates) (Temperature, error)
}
