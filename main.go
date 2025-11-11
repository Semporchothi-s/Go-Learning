package main

import "fmt"

type Shape interface {
	Area() float64
}

type Rectangle struct{
	height, width float64
}

type Circle struct{
	radius float64
}

func (r Rectangle) Area() float64{
	return r.height * r.width
}

func (c Circle) Area() float64{
	return c.radius * 2
}

func Calculate(s Shape) float64{
	return s.Area()
}

func main(){

		rectangle := Rectangle{height: 10, width: 20}
		circle := Circle{radius: 10}

		r1 := Calculate(rectangle)
		r2 := Calculate(circle)

		fmt.Println(r1)
		fmt.Println(r2)
}