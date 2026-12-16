package weather

import (
	"context"
	"fmt"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
)

type Service struct {
	postalCodeProvider PostalCodeProvider
	geocodingProvider  GeocodingProvider
	weatherProvider    WeatherProvider
}

func NewService(postalCodeProvider PostalCodeProvider, geocodingProvider GeocodingProvider, weatherProvider WeatherProvider) *Service {
	return &Service{
		postalCodeProvider: postalCodeProvider,
		geocodingProvider:  geocodingProvider,
		weatherProvider:    weatherProvider,
	}
}

func (s Service) WeatherByPostalCode(ctx context.Context, postalCode location.PostalCode) (Weather, error) {
	address, err := s.postalCodeProvider.FindAddress(ctx, postalCode)
	if err != nil {
		return Weather{}, fmt.Errorf("resolve postal code: %w", err)
	}

	coordinates, err := s.geocodingProvider.Geocode(ctx, address)
	if err != nil {
		return Weather{}, fmt.Errorf("geocode address: %w", err)
	}

	temperature, err := s.weatherProvider.CurrentTemperature(ctx, coordinates)
	if err != nil {
		return Weather{}, fmt.Errorf("gathering weather: %w", err)
	}

	return Weather{
		Temperature: temperature,
	}, nil
}
