package location

import (
	"errors"
)

var ErrInvalidCoordinates = errors.New("invalid coordinates")

type Coordinates struct {
	latitude  float64
	longitude float64
}

func NewCoordinates(latitude, longitude float64) (Coordinates, error) {
	if latitude < -90 || latitude > 90 || longitude < -180 || longitude > 180 {
		return Coordinates{}, ErrInvalidCoordinates
	}

	return Coordinates{
		latitude:  latitude,
		longitude: longitude,
	}, nil
}

func (c Coordinates) Latitude() float64 {
	return c.latitude
}

func (c Coordinates) Longitude() float64 {
	return c.longitude
}
