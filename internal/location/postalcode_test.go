package location_test

import (
	"errors"
	"testing"

	"github.com/mateusosmarin/pos-go-expert-cloud-run/internal/location"
)

func TestNewPostalCode(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{
			name:    "invalid length",
			input:   "123456789",
			want:    "",
			wantErr: location.ErrInvalidPostalCode,
		},
		{
			name:    "not digits",
			input:   "12345-123",
			want:    "",
			wantErr: location.ErrInvalidPostalCode,
		},
		{
			name:    "valid postal code",
			input:   "12345678",
			want:    "12345678",
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			postalCode, err := location.NewPostalCode(tt.input)
			if (err != nil) != (tt.wantErr != nil) || !errors.Is(err, tt.wantErr) {
				t.Errorf("want error = %v, got %v", tt.wantErr, err)
			}
			if postalCode != location.PostalCode(tt.want) {
				t.Errorf("want %s, got %s", tt.want, postalCode)
			}
		})
	}
}
