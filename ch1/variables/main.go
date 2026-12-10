package main

import "fmt"

// This will teach you about variables in Go.

// This is a package level declaration.
// This can be used to declare varaibles that are used across multiple functions in the package.
// This can escaape the rule of 'declared but not used'
var someFlag bool

// Variable with some initial value.
var someString string = "Hello Go! Variables"

func main() {
	// This is shorthand declaration of a variable.
	// This is the idomatic way to declare a variable in Go.
	// This is not applicable for pacakge level variables.
	// The type of the variable is inferred from the intial value.
	i := 42
	fmt.Println(i)
	fmt.Printf("Type of i : %T \n", i)

	fmt.Println(someFlag)
	fmt.Println(someString)
	// Variables declared in a lexical scope but not used will throw a compile time error.

	fmt.Println("Here are more basic types")
	q := 0.0
	p := 'A'
	r := "Hello"
	s := 0 + 128i
	fmt.Printf("Type of p : %T \n", p) //int32 or rune
	fmt.Printf("Type of q : %T \n", q) //float64
	fmt.Printf("Type of r : %T \n", r) //string
	fmt.Printf("Type of s : %T \n", s) //complex128
	// Note that the above are default types.

	/*
		bool , byte , int, uint, rune, float32, float64, complex128
	*/

	// Zero Values
	// When a variable is declared without an initial value, it is given a zero value.
	// The zero value is the default value for the type of the variable.
	var a int
	var b float64
	var c string
	var d bool
	fmt.Println(a) // 0
	fmt.Println(b) // 0
	fmt.Println(c) // ""
	fmt.Println(d) // false

	// Type Conversion
	// Go requires explicit type conversion. Even int8 + int16 is not allowed.
	var someFloat float64 = 3.14
	var someInt = int(someFloat) // naturaly fractional part is truncated.
	fmt.Printf("integer part of %f is %d",someFloat,someInt)
}
