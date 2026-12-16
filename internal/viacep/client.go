package viacep

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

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

func (c *Client) FindAddress(ctx context.Context, postalCode location.PostalCode) (location.Address, error) {
	u, err := url.JoinPath(c.baseURL, "ws", string(postalCode), "json")
	if err != nil {
		return location.Address{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return location.Address{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return location.Address{}, err
	}

	defer resp.Body.Close()

	var body searchResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return location.Address{}, err
	}

	if body.Error == "true" {
		return location.Address{}, location.ErrPostalCodeNotFound
	}

	return location.Address{
		PostalCode: postalCode,
		City:       body.City,
		State:      body.State,
		Country:    "Brasil",
	}, nil
}

type searchResponse struct {
	Error string `json:"erro"`
	City  string `json:"localidade"`
	State string `json:"estado"`
}
