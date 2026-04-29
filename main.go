package main

import (
	"fmt"
	"os"
	"strings"
)

func askToContinue() bool {
	var shouldContinue string

	for {
		fmt.Print("Do you want to continue? (y/n): ")
		fmt.Scanln(&shouldContinue)

		shouldContinue = strings.ToLower(shouldContinue)

		if shouldContinue == "y" {
			return true
		}

		if shouldContinue == "n" {
			return false
		}

		fmt.Println("Invalid input, choose 'y' or 'n'")
	}
}

func validateInputInCelcius(input float64) float64 {
	for {
		fmt.Print("Input temperature in Celcius: ")
		_, err := fmt.Scanln(&input)

		if err != nil {
			fmt.Println("Invalid input, please input a valid temperature in Celcius")

			var discard string
			fmt.Scanln(&discard)
			continue
		}

		return input

	}
}

func convertToFahrenheit(n float64) float64 {
	return (n * 9 / 5) + 32
}

func convertToReamur(n float64) float64 {
	return n * 4 / 5
}

func convertToKelvin(n float64) float64 {
	return n + 273.15
}

func menuOption() int {
	var option int

	for {
		fmt.Print("Input conversion temperature number: ")
		_, err := fmt.Scanln(&option)

		if err != nil {
			fmt.Println("Invalid input, please try again")

			var discard string
			fmt.Scanln(&discard)
			continue
		}

		if option >= 1 && option <= 3 {
			return option
		}

		fmt.Println("Invalid input, please choose between 1, 2, or 3")
	}
}

func main() {
	for {
		var temperatureInCelcius float64

		fmt.Println("================")
		fmt.Println("TEMPERATURE CONVERSION")
		fmt.Println("================")

		validateInputInCelcius(temperatureInCelcius)

		fmt.Println("1. Fahrenheit")
		fmt.Println("2. Reamur")
		fmt.Println("3. Kelvin")

		switch menuOption() {
		case 1:
			fmt.Println("Temperature in fahrenheit", convertToFahrenheit(temperatureInCelcius))
		case 2:
			fmt.Println("Temperatue in Reamur", convertToReamur(temperatureInCelcius))
		case 3:
			fmt.Println("Temperature in Kelvin", convertToKelvin(temperatureInCelcius))
		default:
			fmt.Println("Invalid input")
		}

		if !askToContinue() {
			fmt.Println("Thank you for using this program")
			os.Exit(0)
		}
	}
}
