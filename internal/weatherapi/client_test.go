package weatherapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/weatherapi"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/current.json" {
			t.Errorf("expected URL path /v1/current.json, got %s", r.URL.Path)
		}

		q := r.URL.Query()

		if q.Get("key") != "api-key" {
			t.Errorf("key: want %v, got %v", "api-key", q.Get("key"))
		}

		if q.Get("q") != "-23.427300,-51.937500" {
			t.Errorf("q: want %v, got %v", "-23.427300,-51.937500", q.Get("q"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"current":{"temp_c":21.5}}`))
	}))

	client := weatherapi.NewClient(&http.Client{}, server.URL, "api-key")

	coordinates, _ := location.NewCoordinates(-23.4273, -51.9375)

	temperature, err := client.CurrentTemperature(t.Context(), coordinates)
	if err != nil {
		t.Errorf("failed with %v", err)
	}

	if temperature != 21.5 {
		t.Errorf("temperature: want %v, got %v", 21.5, temperature)
	}
}
