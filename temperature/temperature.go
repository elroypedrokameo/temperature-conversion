package temperature

func CelciusToFahrenheit(n float64) float64 {
	return (n * 9 / 5) + 32
}

func CelciusToReamur(n float64) float64 {
	return n * 4 / 5
}

func CelciusToKelvin(n float64) float64 {
	return n + 273.15
}
