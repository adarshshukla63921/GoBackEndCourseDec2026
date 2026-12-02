package main

// These are grouped imports, we can use this to import multiple packages at once.
// imports are just other packages we can use in our code.
import (
	"app/calc"
	"fmt"
)

func main() {
	// Here we are using our custom package and its EXPORTED function subtract.
	x := calc.Subtract(10.2,12.3)
	fmt.Println(x)
}