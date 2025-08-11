package main

import "fmt"

type IService interface {
	save()
}

func main() {

}

type Emoloyee struct {
	name string
}

func (e *Emoloyee) save() {
	fmt.Print("salam")
}
