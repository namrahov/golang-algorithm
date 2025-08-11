package main

import "fmt"

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {

	slice := []int{1, 2, 3, 4}

	//x = x + y
	//y = x - y
	//x = x - y

	var n = len(slice)
	for i := 0; i < n/2; i++ {
		slice[i] = slice[i] + slice[n-1-i]
		slice[n-1-i] = slice[i] - slice[n-1-i]
		slice[i] = slice[i] - slice[n-1-i]
	}

	fmt.Println(slice)

}
