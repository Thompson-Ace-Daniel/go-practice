package main

import (
	"fmt"
	"math"
)

type shape interface {
	circumf() float64
	area() float64
}

type square struct {
	length float64
}
type circle struct {
	radius float64
}

func (s square) circumf() float64 {
	return s.length * 4
}

func (s square) area() float64 {
	return s.length * s.length
}

func (c circle) circumf() float64 {
	return math.Pi * 2 * c.radius
}

func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func giveShapeDetails(s shape) {
	fmt.Printf("The circumference of %T is: %0.2f \n", s, s.circumf())
	fmt.Printf("The area of %T is: %0.2f\n", s, s.area())
}

func interfaces() {
	shapes := []shape{
		circle{radius: 3},
		square{length: 5},
		circle{radius: 23.45},
		square{length: 12},
	}

	for _, v := range shapes {
		giveShapeDetails(v)
	}
}