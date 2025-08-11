package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {

	var str = "nurlan2"

	var vowelCount int
	var consnantCount int

	var vowels = "aıoueəiöü"

	for i := 0; i < len(str); i++ {
		var symbol = rune(str[i])
		var element = string(str[i])

		if strings.Contains(vowels, element) {
			vowelCount++
		} else if unicode.IsLetter(symbol) {
			consnantCount++
		}
	}

	fmt.Println(vowelCount, consnantCount)

}
