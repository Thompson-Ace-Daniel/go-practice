package main

import "fmt"

func loops () {
	// WHILE LOOP
	x := 0
	for x < 5 {
		fmt.Println("The value 0f x is", x + 1)
		x++
	}

	// FOR LOOP
	for i := 0; i < 10; i++ {
		fmt.Println("The value 0f i is", i + 1)
	}

	// LOOPING THROUGH A SLICE 1
	names := []string{"mario", "luigi", "peach", "bowser"}

	
	for i := 0; i < len(names); i++ {
		fmt.Println("Name: ", names[i])
	}

	// LOOPING THROUGH A SLICE 2
	for index, value := range names {
		fmt.Printf("The position %v is %v \n", index, value)
	}
}