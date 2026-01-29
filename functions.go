package main

func singleReturn(fname string, lname string) string {
	return fname + lname
}

func multipleReturn(age int) (bool, string) {
	return false, "Good Enough"
}

func namedReturn(age int) (isValid bool, Status string) {
	isValid = true
	Status = "Not Enough"
	return
}

func fibonacci(v int) int {
	if v == 0 || v == 1 {
		return v
	}
	return fibonacci(v-1) + fibonacci(v-2)
}
