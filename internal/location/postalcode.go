package location

import "errors"

var (
	ErrInvalidPostalCode  = errors.New("invalid postal code")
	ErrPostalCodeNotFound = errors.New("can not find postal code")
)

type PostalCode string

func NewPostalCode(postalCode string) (PostalCode, error) {
	if len(postalCode) != 8 {
		return "", ErrInvalidPostalCode
	}

	for _, r := range postalCode {
		if r < '0' || r > '9' {
			return "", ErrInvalidPostalCode
		}
	}

	return PostalCode(postalCode), nil
}
