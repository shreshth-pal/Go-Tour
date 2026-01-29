package main

import "fmt"

func loop() {
	for i := 1; i < 10; i++ {
		fmt.Println(i)
	}

	arr := [7]string{"a", "b", "c", "d", "e", "f", "g"}

	for idx, ch := range arr {
		fmt.Println(idx, ch)
	}
}
