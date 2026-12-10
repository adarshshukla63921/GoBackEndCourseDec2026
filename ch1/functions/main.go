package main

import "fmt"

// Everything about functions in Go.

// function is a reusable piece of code that performs a specfic task.
// function can take 0 or more params
func add(x , y int) int {
	return x + y
}

// function can give multiple return values
func swap(x , y string) (string, string) {
	return y ,x 
}

// Named return values.
// Should be used to capture meaning of return values.
// Should not be used to in long functions, hurts readability.
func split(sum int) (x , y int) {
	x = sum * 4 / 9
	y= sum -x
	return
}

func main(){
	x := add(10,20)
	fmt.Println(x)
	word2 , word1 := swap("Hello", "World")
	fmt.Println(word1,word2)

	x , y  := split(99)
	fmt.Println(x,y)
}