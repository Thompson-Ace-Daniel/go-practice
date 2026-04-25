package main

import (
	"fmt"
	"strings"
)

func getInitials(n string) (string, string) {
	a := strings.ToUpper(n)
	b := strings.Split(a, " ")

	var initials []string
	for _, v := range b {
		initials = append(initials, v[:1])
	}

	if len(initials) > 1 {
		return initials[0], initials[1]
	}

	return initials[0], "_"
}

func formatStatement(x string, y string) {
	fmt.Printf("Your initials are: %v. %v. \n", x, y)
}

func initials() {
	fn1, sn1 := getInitials("maxim kelly")
	fn2, sn2 := getInitials("oscar moco")
	fn3, sn3 := getInitials("orion")
	fn4, sn4 := getInitials("tatsuya nero sonia")
	
	formatStatement(fn1, sn1)
	formatStatement(fn2, sn2)
	formatStatement(fn3, sn3)
	formatStatement(fn4, sn4)
}