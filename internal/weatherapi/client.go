package weatherapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weather"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewClient(httpClient *http.Client, baseURL string, apiKey string) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		apiKey:     apiKey,
	}
}

func (c Client) CurrentTemperature(ctx context.Context, coordinates location.Coordinates) (weather.Temperature, error) {
	endpoint, err := url.JoinPath(c.baseURL, "v1/current.json")
	if err != nil {
		return 0, fmt.Errorf("build url: %w", err)
	}

	params := url.Values{}
	params.Set("key", c.apiKey)
	params.Set("q", fmt.Sprintf("%f,%f", coordinates.Latitude(), coordinates.Longitude()))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return 0, fmt.Errorf("create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	var currentWeather currentWeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&currentWeather); err != nil {
		return 0, fmt.Errorf("decode response: %w", err)
	}

	return weather.Temperature(currentWeather.Current.TemperatureCelsius), nil
}

type currentWeatherResponse struct {
	Current struct {
		TemperatureCelsius float64 `json:"temp_c"`
	} `json:"current"`
}
