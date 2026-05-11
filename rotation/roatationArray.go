package main

import (
	"fmt"
	"sort"
)

func isSorted(arr []int) bool {
	for i := 1; i < len(arr); i++ {
		if arr[i-1] > arr[i] {
			return false
		}
	}
	return true
}

func findAnswer(arr []int) int {
	n := len(arr)

	for k := 1; k <= n; k++ {
		firstPart := append([]int{}, arr[:k]...)
		sort.Ints(firstPart)

		newArr := append([]int{}, arr[k:]...)
		newArr = append(newArr, firstPart...)

		if isSorted(newArr) {
			return k
		}
	}

	return -1
}

func main() {
	arr := []int{10, 30, 20, 40, 60}

	answer := findAnswer(arr)
	fmt.Println(answer)
}
