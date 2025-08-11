package main

import "fmt"

func main() {
	var str = "nurlan"

	resultMap := make(map[string]int)

	for _, element := range str {
		element := string(element)

		if val, exist := resultMap[element]; exist {
			resultMap[element] = val + 1
		} else {
			resultMap[element] = 1
		}
	}
	
	fmt.Println(resultMap)
}
