package main

import "fmt"

func main() {
	var str = "nurlan"

	runes := []rune(str)
	var n = len(runes)

	for i := 0; i < n/2; i++ {
		runes[i], runes[n-1-i] = runes[n-1-i], runes[i]
	}

	fmt.Println(string(runes))
}
