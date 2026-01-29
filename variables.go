package main

import (
	"fmt"
)

func main_variables() {
	type_of_variables()
	implied_variables()
	multiple_declartion()
	multiple_declartion_2()
	constants()
}

func type_of_variables() {
	// types of variables
	var a int = 0
	var b float32 = 2.3
	var c bool = true
	var d string = "Hello"

	fmt.Println(a, b, c, d)
}

func implied_variables() {
	a := 3
	b := 3.3
	c := false
	d := "World"

	fmt.Println(a, b, c, d)
}

func multiple_declartion() {
	//same type
	var a, b, c int = 2, 3, 5
	fmt.Println(a, b, c)

}

func multiple_declartion_2() {
	//same type
	var a, b, c = 2.3, "hello", 5
	fmt.Println(a, b, c)

}
