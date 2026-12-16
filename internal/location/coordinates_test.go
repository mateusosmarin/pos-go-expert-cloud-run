package location_test

import (
	"errors"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
)

func TestNewCoordinates(t *testing.T) {
	tests := []struct {
		name    string
		input   [2]float64
		wantErr error
	}{
		{"latitude above 90", [2]float64{91, 0}, location.ErrInvalidCoordinates},
		{"latitude below -90", [2]float64{-91, 0}, location.ErrInvalidCoordinates},
		{"longitude above 180", [2]float64{0, 181}, location.ErrInvalidCoordinates},
		{"longitude below -180", [2]float64{0, -181}, location.ErrInvalidCoordinates},
		{"valid coordinates", [2]float64{90, 180}, nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := location.NewCoordinates(tt.input[0], tt.input[1])
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("want error = %v, got %v", tt.wantErr, err)
			}
		})
	}
}
