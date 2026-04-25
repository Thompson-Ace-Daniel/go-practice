package main

import "fmt"

func maps() {
	foodPrices := map[string]float64{
		"soup":  50000,
		"rice":  4999.99,
		"beans": 7999.99,
		"fish":  15000,
		"meat":  15000,
	}

	fmt.Println(foodPrices)
	fmt.Println(foodPrices["soup"])

	for k,v := range foodPrices {
		fmt.Printf("%v - %0.2f \n", k, v)
	}
}