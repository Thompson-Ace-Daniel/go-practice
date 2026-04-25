package main

import (
	"fmt"
	"os"
	"strings"
	"unicode/utf8"
)

type bill struct {
	name  string
	items map[string]float64
	tip   float64
}

func newBill(n string) bill {

	r, _ := utf8.DecodeLastRuneInString(n)

	if r != 's' {
		n = n + "'s bill"
	} else {
		n = n + "' bill"
	}

	b := bill{
		name:  n,
		items: make(map[string]float64),
		tip:   0,
	}

	return b
}

// Format the bill
func (b *bill) format() string {
	upperName := strings.ToUpper(b.name[:1])
	restNames := b.name[1:]
	name := fmt.Sprintf("%v%v", upperName, restNames)
	fs := fmt.Sprintf("Bill Breakdown: %v\n\n", name)
	var total float64 = 0

	// Items list
	for k, v := range b.items {
		firstLetter := strings.ToUpper(k[:1])
		restLetters := k[1:]

		k := firstLetter + restLetters
		fs += fmt.Sprintf("%v%v$%0.2f \n", k+":", calculateDots(len(k) + 1), v)
		total += v
	}

	fs += fmt.Sprintf("%v%v$%0.2f \n\n", "Tip"+":", calculateDots(4), b.tip)
	total += b.tip

	fs += fmt.Sprintf("%v%v$%0.2f\n", "Total:", calculateDots(6), total)
	return fs
}


func (b *bill) formatPreview() string {
	upperName := strings.ToUpper(b.name[:1])
	restNames := b.name[1:]
	name := fmt.Sprintf("%v%v", upperName, restNames)
	fs := fmt.Sprintf("\n\033[36mBill Breakdown: %v\033[0m \n\n", name)
	var total float64 = 0

	// Items list
	for k, v := range b.items {
		firstLetter := strings.ToUpper(k[:1])
		restLetters := k[1:]

		k := firstLetter + restLetters
		fs += fmt.Sprintf("%v%v$%0.2f \n", k+":", calculateDots(len(k) + 1), v)
		total += v
	}

	fs += fmt.Sprintf("%v%v$%0.2f \n", "Tip"+":", calculateDots(4), b.tip)
	total += b.tip

	fs += fmt.Sprintf("\n\033[32m%v%v$%0.2f\033[0m\n", "Total:", calculateDots(6), total)
	return fs
}


// Update Tip

func (b *bill) updateTip(tip float64) {
	b.tip = tip
}

// Add Item

func (b *bill) addItem(key string, price float64) {
	b.items[key] = price
}

// Save Bill

func (b *bill) saveBill() {
	data := []byte(b.format())
	err := os.WriteFile("bills/"+b.name+".txt", data, 0644)

	if err != nil {
		panic(err)
	}
	fmt.Println("Bill was saved to file")
}