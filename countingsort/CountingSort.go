package main

import "fmt"

func main() {

	var ageArray [10]int
	ageArray[0] = 3
	ageArray[1] = 1
	ageArray[2] = 3
	ageArray[3] = 1
	ageArray[4] = 5
	ageArray[5] = 1
	ageArray[6] = 7
	ageArray[7] = 8
	ageArray[8] = 9
	ageArray[9] = 3

	var max = 0

	for i := 0; i < len(ageArray); i++ {
		if max < ageArray[i] {
			max = ageArray[i]
		}
	}

	ageDistributionArray := make([]int, max+1)

	for i := 0; i < len(ageArray); i++ {
		var element = ageArray[i]
		ageDistributionArray[element-1]++
	}

	fmt.Println(ageDistributionArray)

	var sortedAge []int

	for i := 0; i < len(ageDistributionArray); i++ {

		var element = ageDistributionArray[i]
		for j := 1; j <= element; j++ {
			sortedAge = append(sortedAge, i+1)
		}
	}

	fmt.Println(sortedAge)

}
