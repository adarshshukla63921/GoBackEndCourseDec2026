package main

import "fmt"

// This is about learning pointers in Go.

// Pointers hold the memory address of a value.
// *T holds the memory address of type T.
// Zero value of a pointer is nil

// why use pointers at all ?
// Go is 'pass by value'
// Go funcs receive a copy of variables, not the varaibles themselves.
// Any change in those copies, remains inside the funca and original remains unaffected.
func wrongIncrement(n int){
	n = n + 1 // modifies the copy of original value ie n
}

// this func accepts a pointers to an int
func correctIncrement(n *int){
	// inc the value at the address of intput pointer by 1.
	*n = *n + 1
}

func main(){
	age := 23

	// READ AS : p contains the exact memory address of 'age' 
	p := &age
	// READ AS : x contains the value stored at p
	x := *p

	fmt.Println(age) // the value
	fmt.Println(p) // the address that value is stored at.
	fmt.Println(x) // accessing the same value but through it's address rather than directly.

	*p = 25 // *p => whatever value exists at address p, is now this (25)
	// yes, you can modify a value of a variable, using its address
	fmt.Println(age)

	numToInc := 10
	wrongIncrement(numToInc)
	fmt.Println("numToInc, wrongIncrementMethod :",numToInc) // the original value is unchanged.

	correctIncrement(&numToInc)
	fmt.Println("numToInc , correctIncementMethod :",numToInc) // the original value is changed.
}