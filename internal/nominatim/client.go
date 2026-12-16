package nominatim

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(httpClient *http.Client, baseURL string) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

type Query struct {
	PostalCode string
	City       string
	State      string
	Country    string
}

func (c Client) Geocode(ctx context.Context, address location.Address) (location.Coordinates, error) {
	endpoint, err := url.JoinPath(c.baseURL, "search")
	if err != nil {
		return location.Coordinates{}, fmt.Errorf("build url: %w", err)
	}

	params := url.Values{}
	params.Set("postalcode", string(address.PostalCode))
	params.Set("city", address.City)
	params.Set("state", address.State)
	params.Set("country", address.Country)
	params.Set("format", "jsonv2")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return location.Coordinates{}, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "weather-by-postal-code/1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return location.Coordinates{}, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return location.Coordinates{}, fmt.Errorf("nominatim returned status %d", resp.StatusCode)
	}

	var results []searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&results); err != nil {
		return location.Coordinates{}, fmt.Errorf("decode response: %w", err)
	}

	if len(results) == 0 {
		return location.Coordinates{}, location.ErrAddressNotFound
	}

	latitude, err := strconv.ParseFloat(results[0].Latitude, 64)
	if err != nil {
		return location.Coordinates{}, fmt.Errorf("parse latitude: %w", err)
	}

	longitude, err := strconv.ParseFloat(results[0].Longitude, 64)
	if err != nil {
		return location.Coordinates{}, fmt.Errorf("parse longitude: %w", err)
	}

	return location.NewCoordinates(
		latitude,
		longitude,
	)
}

type searchResponse struct {
	Latitude  string `json:"lat"`
	Longitude string `json:"lon"`
}
