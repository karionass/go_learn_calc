package main

import (
	"fmt"
)

func main() {
	var x, y float32
	op := ""
	fmt.Scan(&x, &y, &op)

	const (
		div = "/"
		mul = "*"
		sub = "-"
		add = "+"
		mod = "%"
	)

	switch op {
	case div:
		if y == 0 {
			fmt.Println("Делить на ноль нельзя!")
			return
		}
		fmt.Println(x / y)
	case mul:
		fmt.Println(x * y)
	case sub:
		fmt.Println(x - y)
	case add:
		fmt.Println(x + y)
	case mod:
		fmt.Println(int(x) % int(y))
	default:
		fmt.Println("Invalid operation")
	}
	if y == 0 {
		fmt.Println("Делить на ноль нельзя!")
	}
}
