package main

import (
	"fmt"
	"math"
)

func calculateArea(r float64) float64 {
	var area float64 = math.Pi * r *r
	return area
}

func area() {
	a1 := calculateArea(10)
	fmt.Printf("The area of the circle is %0.2f", a1)
}