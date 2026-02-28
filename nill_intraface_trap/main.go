package main

import "fmt"

type Speaker interface {
	Speak()
}

type Dog struct{}

func (d Dog) Speak() {
	fmt.Println("Woof")
}

func main() {
	var s Speaker
	var d *Dog = nil

	s = d

	fmt.Println(s == nil)
}
