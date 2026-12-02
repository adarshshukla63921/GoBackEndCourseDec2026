package main

import "fmt"

// Everything about functions in Go.

// function is a reusable piece of code that performs a specfic task.
// function can take 0 or more params
func add(x , y int) int {
	return x + y
}

func main(){
	x := add(10,20)
	fmt.Println(x)
}