package main

import "fmt"

func main() {

	var first = 1
	var second = 1
	var next int

	for i := 3; i <= 5; i++ {

		next = first + second

		first = second
		second = next
	}

	fmt.Println(next)
}
