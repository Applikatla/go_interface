package main

import "fmt"

type Animal interface {
	Sound() string
}

type Dog struct {
	Name string
}

type Cat struct {
	Name string
}

func (d Dog) Sound() string {
	return d.Name
}

func (c Cat) Sound() string {
	return c.Name
}

func main() {
	var Animal Animal
	dog := Cat{
		Name: "kitty",
	}
	Animal = dog
	fmt.Println("cat: ", Animal)
	v, ok := Animal.(Dog)
	if !ok {
		fmt.Printf("Dog should satisfy Animal interface: %v", ok)
	}
	fmt.Println("value: ", v)
	cat := Dog{
		Name: "doggy",
	}
	Animal = cat
	check, ok := Animal.(Cat)
	if !ok {
		fmt.Printf("Cat should satify Animal interface: %v", ok)
	}
	fmt.Println("cat value: ", check)
	fmt.Println("dog: ", Animal)
}
