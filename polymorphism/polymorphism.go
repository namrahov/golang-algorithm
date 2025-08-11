package main

import "fmt"

type IService interface {
	sound()
}
type Do struct {
	voice string
}

type Re struct {
	voice string
}

func (d Do) sound() {
	fmt.Println(d.voice)
}

func (r Re) sound() {
	fmt.Println(r.voice)
}

func save(i IService) {
	i.sound()
}

func main() {

	do := Do{
		voice: "hello do",
	}

	re := Re{
		voice: "hello re",
	}

	save(do)
	save(re)

}
