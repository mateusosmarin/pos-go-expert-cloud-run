package main_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	api "github.com/mateusosmarin/pos-go-expert-cloud-run/cmd/api"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
)

type serviceMock func() (weather.Weather, error)

func (s serviceMock) WeatherByPostalCode(ctx context.Context, postalCode location.PostalCode) (weather.Weather, error) {
	return s()
}

func TestServer_Success(t *testing.T) {
	server := api.NewServer(serviceMock(func() (weather.Weather, error) {
		return weather.Weather{Temperature: weather.Temperature(21.5)}, nil
	}))
	mux := &http.ServeMux{}
	server.RegisterRoutes(mux)
	httpServer := httptest.NewServer(mux)
	endpoint, err := url.JoinPath(httpServer.URL, "api/v1/weather/12345678")
	if err != nil {
		t.Errorf("build endpoint: %v", err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		t.Errorf("build request: %v", err)
	}
	resp, err := httpServer.Client().Do(req)
	if err != nil {
		t.Errorf("send request: %v", err)
	}
	defer resp.Body.Close()
	var body struct {
		Celsius    float64 `json:"temp_C"`
		Fahrenheit float64 `json:"temp_F"`
		Kelvin     float64 `json:"temp_K"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("decode response: %v", err)
	}
	temperature := weather.Temperature(body.Celsius)
	if body.Celsius != 21.5 {
		t.Errorf("celsius: want %v, got %v", 21.5, body.Celsius)
	}
	if body.Fahrenheit != temperature.Fahrenheit() {
		t.Errorf("fahrenheit: want %v, got %v", temperature.Fahrenheit(), body.Fahrenheit)
	}
	if body.Kelvin != temperature.Kelvin() {
		t.Errorf("kelvin: want %v, got %v", temperature.Kelvin(), body.Kelvin)
	}
}

func TestServer_Error(t *testing.T) {
	server := api.NewServer(serviceMock(func() (weather.Weather, error) {
		return weather.Weather{}, location.ErrInvalidPostalCode
	}))
	mux := &http.ServeMux{}
	server.RegisterRoutes(mux)
	httpServer := httptest.NewServer(mux)
	endpoint, err := url.JoinPath(httpServer.URL, "api/v1/weather/12345-678")
	if err != nil {
		t.Errorf("build endpoint: %v", err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		t.Errorf("build request: %v", err)
	}
	resp, err := httpServer.Client().Do(req)
	if err != nil {
		t.Errorf("send request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("status code: %v, want %v", resp.StatusCode, http.StatusUnprocessableEntity)
	}
	var body struct {
		Title  string `json:"title"`
		Status int    `json:"status"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Errorf("decode response: %v", err)
	}
	if body.Status != http.StatusUnprocessableEntity {
		t.Errorf("status code: %v, want %v", body.Status, http.StatusUnprocessableEntity)
	}
	if body.Title != "Invalid postal code" {
		t.Errorf("error message: %v, want %v", body.Title, "Invalid postal code")
	}
}
