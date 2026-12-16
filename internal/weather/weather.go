package weather

type Weather struct {
	Temperature Temperature
}

// Temperature is the measured temperature in celsius
type Temperature float64

func (t Temperature) Celsius() float64 {
	return float64(t)
}

func (t Temperature) Fahrenheit() float64 {
	return float64(t)*1.8 + 32
}

func (t Temperature) Kelvin() float64 {
	return float64(t) + 273
}
