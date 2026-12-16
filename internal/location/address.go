package location

import "errors"

var ErrAddressNotFound = errors.New("address not found")

type Address struct {
	PostalCode PostalCode
	City       string
	State      string
	Country    string
}
