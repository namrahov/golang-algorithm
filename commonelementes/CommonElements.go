package main

import "fmt"

func main() {
	var arr1 [3]int
	var arr2 [3]int

	arr1[0] = 1
	arr1[1] = 3
	arr1[2] = 4

	arr2[0] = 1
	arr2[1] = 4
	arr2[2] = 7

	secondMap := make(map[int]int)

	for i := 0; i < len(arr2); i++ {
		secondMap[arr2[i]] = arr2[i]
	}

	for i := 0; i < len(arr1); i++ {
		if val, exist := secondMap[arr1[i]]; exist {
			fmt.Println(val)
		}
	}
}
