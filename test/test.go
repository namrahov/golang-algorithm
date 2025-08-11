package main

import "fmt"

func main() {

	var str = "nurlan"

	m := make(map[string]int)

	for i := 0; i < len(str); i++ {
		var element = string(str[i])

		if val, exist := m[element]; exist {
			m[element] = val + 1
		} else {
			m[element] = 1
		}
	}

	fmt.Println(m)

}
