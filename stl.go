package main

import (
	"fmt"
	"sort"
	"strings"
)

func stl() {
	greeting := "Hello from the other side"
	nums := []int{44, 245, 464, 4677, 75}
	fmt.Println(strings.Contains(greeting, "Hello"));
	sort.Ints(nums)
	fmt.Println(nums)
}