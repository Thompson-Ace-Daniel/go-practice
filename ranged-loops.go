package main

import (
	"fmt"
	"sort"
	"strings"
)

func rangedLoop() {

	names := []string{"mario", "luigi", "peach", "bowser"}
	sort.Strings(names)

	for index, value := range names {
		fmt.Printf("The position %v is %v alphabetically \n", index + 1, strings.ToUpper(value))
	}
}