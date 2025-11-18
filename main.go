// Generic function.
package main

import (
	"fmt" 
)

func Sum[T int | float64] (a,b T) T{
	return a + b
}


func main(){
	intTotal := Sum(5, 5)
	floatTotal := Sum(5, 10.5)

	fmt.Printf("Int output: %v\n", intTotal)
	fmt.Printf("Float output: %v\n", floatTotal)
}