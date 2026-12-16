package nominatim_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/nominatim"
)

func TestClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("expected URL path /search, got %s", r.URL.Path)
		}

		if r.Header.Get("User-Agent") == "" {
			t.Errorf("missing User-Agent")
		}

		q := r.URL.Query()

		if q.Get("postalcode") != "12345678" {
			t.Errorf("postalcode: want %v, got %v", "12345678", q.Get("postalcode"))
		}

		if q.Get("city") != "Maringá" {
			t.Errorf("city: want %v, got %v", "Maringá", q.Get("city"))
		}

		if q.Get("state") != "Paraná" {
			t.Errorf("state: want %v, got %v", "Paraná", q.Get("state"))
		}

		if q.Get("country") != "Brasil" {
			t.Errorf("country: want %v, got %v", "Brasil", q.Get("country"))
		}

		if q.Get("format") != "jsonv2" {
			t.Errorf("format: want %v, got %v", "jsonv2", q.Get("format"))
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`[{"lat":"-23.4273","lon":"-51.9375"}]`))
	}))

	client := nominatim.NewClient(&http.Client{}, server.URL)

	coordinates, err := client.Geocode(t.Context(), location.Address{
		PostalCode: "12345678",
		City:       "Maringá",
		State:      "Paraná",
		Country:    "Brasil",
	})
	if err != nil {
		t.Errorf("failed with %v", err)
	}

	if coordinates.Latitude() != -23.4273 || coordinates.Longitude() != -51.9375 {
		t.Errorf("expected (%v, %v), got (%v, %v)", -23.4273, -51.9375, coordinates.Latitude(), coordinates.Longitude())
	}
}
