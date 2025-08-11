package main

import "fmt"

func main() {
	var arr = [10]int{0, 1, 2, 3, 4, 5, 6, 7, 9, 8}
	var n = len(arr)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	fmt.Println(arr)
}
