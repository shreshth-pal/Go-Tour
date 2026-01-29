package main

import "fmt"

//Comment
/*Multi Comment
 */

func array() {
	//declared
	var a = [3]int{0, 1}
	//inferred
	var b = [...]int{3, 5, 6}

	//partial initialization
	var c = [...]int{9: 1}

	fmt.Println(a)
	fmt.Println(b)
	fmt.Println(c)
	fmt.Println(len(c))
}

//declaring without var makes it slice
func slice() {

	a := []int{1, 2}
	b := []int{3, 5}
	var c = [6]int{1, 2, 3, 5, 6, 6}
	d := c[2:4]
	e := d
	d[1] = 7
	e = append(e, d...)
	e[1] = 9
	fmt.Println(cap(a), len(a))
	fmt.Println(cap(b), len(b))
	fmt.Println(d)
	fmt.Println(e)
}

func sliceUsingMake() {
	a := make([]int, 5, 10)
	fmt.Println(len(a), cap(a))
	// a[7] = 2
	// fmt.Println(len(a), cap(a), a)
}
