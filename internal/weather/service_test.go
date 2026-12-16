package weather_test

import (
	"context"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
)

type postalCodeProviderMock struct{}

func (p postalCodeProviderMock) FindAddress(ctx context.Context, postalCode location.PostalCode) (location.Address, error) {
	return location.Address{
		PostalCode: "12345678",
		City:       "Maringá",
		State:      "Paraná",
		Country:    "Brasil",
	}, nil
}

type geocodingProviderMock struct{}

func (p geocodingProviderMock) Geocode(ctx context.Context, address location.Address) (location.Coordinates, error) {
	return location.NewCoordinates(-23.4273, -51.9375)
}

type weatherProviderMock struct{}

func (p weatherProviderMock) CurrentTemperature(ctx context.Context, coordinates location.Coordinates) (weather.Temperature, error) {
	return weather.Temperature(21.5), nil
}

func TestClient(t *testing.T) {
	service := weather.NewService(postalCodeProviderMock{}, geocodingProviderMock{}, weatherProviderMock{})

	currentWeather, err := service.WeatherByPostalCode(t.Context(), "12345678")
	if err != nil {
		t.Errorf("failed with %v", err)
	}

	if currentWeather.Temperature != 21.5 {
		t.Errorf("temperature: want %v, got %v", 21.5, currentWeather.Temperature)
	}
}
