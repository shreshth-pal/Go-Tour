package main

import "fmt"

func controlStatement() {
	a := 5
	if a < 10 {
		fmt.Println("Yes")
	} else {
		fmt.Println("No")
	}

	switch {
	case a < 10:
		fmt.Println("Less than 10")
	case a < 7:
		fmt.Println("Less than 7")
	default:
		fmt.Println("Less than equal to 5")
	}
}
