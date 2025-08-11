package main

import "fmt"

func main() {

	fmt.Print(isPrime(19))
}

func isPrime(number int) bool {

	for i := 2; i < number/2; i++ {
		if number%i == 0 {
			return false
		}
	}

	return true
}
