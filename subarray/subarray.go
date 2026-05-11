package main

import "fmt"

func subarraySum(nums []int, k int) int {
	count := 0
	sum := 0

	freq := map[int]int{
		0: 1,
	}

	for _, num := range nums {
		sum += num

		if val, ok := freq[sum-k]; ok {
			count += val
		}

		freq[sum]++
	}

	return count
}

func main() {
	arr := []int{1, 4, 5, 1, 11, 10, 9, 1}
	k := 10

	fmt.Println(subarraySum(arr, k)) // 2
}
