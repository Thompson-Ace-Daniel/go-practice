package main

import "fmt"

func sayHello(n string) {
	fmt.Println("Hello", n)
}

func sayBye(n string) {
	fmt.Println("Bye", n)
}

func cycleNames(a []string, f func(string)) {
	for _, value := range a {
		f(value)
	}
}

func greet() {
	names := []string{"Alice", "Barry", "Carol", "Daniel", "Eleanor"}
	cycleNames(names, sayHello)
	cycleNames(names, sayBye)
}