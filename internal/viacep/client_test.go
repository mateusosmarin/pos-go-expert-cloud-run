package viacep_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/viacep"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/ws/12345678/json" {
			t.Errorf("expected URL path /ws/12345678/json, got %s", r.URL.Path)
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"localidade":"Maringá","estado":"Paraná"}`))
	}))

	client := viacep.NewClient(&http.Client{}, server.URL)

	address, err := client.FindAddress(t.Context(), location.PostalCode("12345678"))
	if err != nil {
		t.Errorf("failed with %v", err)
	}

	if address.PostalCode != "12345678" {
		t.Errorf("postal code: want %v, got %v", "12345678", address.PostalCode)
	}

	if address.City != "Maringá" {
		t.Errorf("city: want %v, got %v", "Maringá", address.City)
	}

	if address.State != "Paraná" {
		t.Errorf("state: want %v, got %v", "Paraná", address.State)
	}

	if address.Country != "Brasil" {
		t.Errorf("country: want %v, got %v", "Brasil", address.Country)
	}
}
