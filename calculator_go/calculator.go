package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput(prompt string, r *bufio.Reader) (string, error) {
	
	fmt.Print(prompt)

	input, err := r.ReadString('\n')

	if err != nil {
		panic(err)
	}

	return strings.TrimSpace(input), err
}

func parseValue(v string) float64 {
	val, _ := strconv.ParseFloat(v, 64)
	return val
}

func calculator() {
	reader := bufio.NewReader(os.Stdin)
	input, _ := getInput("\nEnter (1) -> Addition  Enter (2) -> Subtraction   Enter (3) -> Multiplication\nEnter (4) -> Division   Enter (5) -> Exit\n", reader)

	switch input {
	case "1": a, _ := getInput("Enter first value: ", reader)
						b, _ := getInput("Enter second value: ", reader)
						fmt.Printf("%v\n", parseValue(a) + parseValue(b))
						calculator()
	case "2": a, _ := getInput("Enter first value: ", reader)
						b, _ := getInput("Enter second value: ", reader)
						fmt.Printf("%v\n", parseValue(a) - parseValue(b))
						calculator()
	case "3": a, _ := getInput("Enter first value: ", reader)
						b, _ := getInput("Enter second value: ", reader)
						fmt.Printf("%v\n", parseValue(a) * parseValue(b))
						calculator()
	case "4": a, _ := getInput("Enter first value: ", reader)
						b, _ := getInput("Enter second value: ", reader)
						fmt.Printf("%v\n", parseValue(a) / parseValue(b))
						calculator()
	case "5": fmt.Println("======CALCULATOR EXITED SUCCESSFULLY================")
	default: fmt.Println("Invalid Input")
						calculator()
	}
}

func main() {
	fmt.Println("=========GOPHER LANG CALCULATOR=====================")
	calculator()
}