package main

import "fmt"

type Animal interface {
	MakeSound() string
}

type Dog struct {
	Name string
}

func (d Dog) MakeSound() string {
	return d.Name
}

type Cat struct {
	Name string
}

func (c Cat) MakeSound() string {
	return c.Name
}

func Speak(a Animal) {
	fmt.Println(a.MakeSound())
}

func main() {
	dog := Dog{
		Name: "munni",
	}

	cat := Cat{
		Name: "catty",
	}

	Speak(dog)
	Speak(cat)
}
