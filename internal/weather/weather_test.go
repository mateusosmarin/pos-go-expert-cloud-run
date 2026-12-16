package weather_test

import (
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
)

func TestTemperature(t *testing.T) {
	temperature := weather.Temperature(21.5)

	if temperature.Celsius() != 21.5 {
		t.Errorf("celsius: want %v, got %v", 21.5, temperature.Celsius())
	}

	if temperature.Fahrenheit() != 70.7 {
		t.Errorf("fahrenheit: want %v, got %v", 70.7, temperature.Fahrenheit())
	}

	if temperature.Kelvin() != 294.5 {
		t.Errorf("kelvin: want %v, got %v", 294.5, temperature.Kelvin())
	}
}
