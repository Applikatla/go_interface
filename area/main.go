package main

import "fmt"

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Length float64
	Width  float64
}

type Circle struct {
	Radius float64
}

func (r Rectangle) Area() float64 {
	return r.Length * r.Width
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func CalcArea(s Shape) string {
	return fmt.Sprintf("area of shape is: %f", s.Area())
}

func main() {
	rect := Rectangle{
		Length: 3,
		Width:  4,
	}

	circ := Circle{
		Radius: 5,
	}

	shapes := []Shape{rect, circ}

	for _, s := range shapes {
		fmt.Println(s.Area())
	}
}
