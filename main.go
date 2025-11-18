// Pointer with Type and Struct
package main

import (
	"fmt" 
)

type User struct{
	Name string
}

func main(){
	
	a := 10
	p := &a // address of a

	fmt.Printf("Value of a is %v and its address is %v\n", *p, p)

	*p = 20
	fmt.Printf("Value of a after modify is %v\n", *p)


	s := &User{Name: "sem"}
	fmt.Printf("Name is %v\n", s.Name)

	s.Name = "jo"
	fmt.Printf("Name after modify is %v\n", s.Name)
}