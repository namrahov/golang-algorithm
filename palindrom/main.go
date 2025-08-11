package main

import (
	"fmt"
)

func main() {
	var str = "anna"

	fmt.Println(isPalindrom(str))
}

func isPalindrom(str string) bool {
	//charArray := []rune(str)

	var n = len(str)

	for i := 0; i < n/2; i++ {
		element := str[i]

		if element != str[n-1-i] {
			return false
		}
	}

	return true
}
