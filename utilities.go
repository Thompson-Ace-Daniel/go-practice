package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func calculateDots(n int) string {
	var maxPad int = 25
	dotCount := maxPad - n
	var dots strings.Builder

	for range dotCount {
		dots.WriteString(".")
	}

	return dots.String()
}

func getInput(prompt string, r *bufio.Reader) (string, error) {
	fmt.Print(prompt)
	input, err := r.ReadString('\n')
	return strings.TrimSpace(input), err
}

func createBill() bill {
	reader := bufio.NewReader(os.Stdin)

	name, _ := getInput("\033[36mCreate a new bill name: \033[0m", reader)

	b := newBill(name)

	return b
}

func promptOptions(b bill) {
	reader := bufio.NewReader(os.Stdin)
	opt, _ := getInput("\033[34mEnter (a) -> to add item, (t) -> to add tip and (s) -> to save bill: \033[0m", reader)
	switch opt {
		case "a": {
			name, _ := getInput("Enter Item name: ", reader)
			price, _ := getInput("Enter Item price ($): ", reader)

			p, err := strconv.ParseFloat(price, 64)

			if err != nil {
				fmt.Println("\033[33mPrice mist be a number\033[0m")
				promptOptions(b)
			}

			b.addItem(name, p)
			fmt.Println("\033[32mItem added...\033[0m")
			promptOptions(b)
		}
		case "t": {
			tip, _ := getInput("Enter tip amount ($): ", reader)
			t, err := strconv.ParseFloat(tip, 64)

			if err != nil {
				fmt.Println("\033[33mTip must be a number\033[0m")
				promptOptions(b)
			}

			b.updateTip(t)
			fmt.Println("\033[32mTip updated...\033[0m")
			promptOptions(b)
		}
		case "s": {
			fmt.Println("\033[32mBill saved!\033[0m")
			b.saveBill()
		}
		default:
			fmt.Println("\033[33mThat's not a valid option!\033[0m")
			promptOptions(b)
	}
}