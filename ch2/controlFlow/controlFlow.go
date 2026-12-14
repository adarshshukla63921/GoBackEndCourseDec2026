package main

import (
	"fmt"
	"math"
	"runtime"
)

func pow(base, exp, limit int) float64 {
	// if with a short statement.
	// the power will be calc, before the condtional
	if v := math.Pow(float64(base),float64(exp)); v < float64(limit) {
		// v only exists in this scope alone.
		return v
	}else{
		fmt.Printf("Limit Exceeded : %d , where limit is %d  \n",int(v),limit)
	}
	// return v => would give error.  
	return float64(limit)
}

func getOS(){
	// switch cases are easy way to write long if else branches
	// they are evaluated top to bottom, stopping when a case succeeds
	
	switch os := runtime.GOOS; os {
	case "darwin":
		fmt.Println("DARWIN")
	case "linux":
		fmt.Println("LINUX")
	case "windows":
		fmt.Println("WINDOWS")
	default:
		fmt.Println("UNIDENTIFIED")
	}
}

func deferFunc(){
	fmt.Println("Hi There")
	defer fmt.Println("now exiting")
	fmt.Println("In this scope, this lines comes below defer but will be executed before it.")
}

func main() {
	// conditionals in go lang.

	// using if
	// condition is not surrounded by ()
	// { } are needed.
	age := 23
	if age >= 18 {
		fmt.Println("User is an adult")
	}

	fmt.Println("myPow(2,3,100) :",pow(2,3,100)) // 2^3 is within limit of 100.
	fmt.Println("myPow(16,2,100)",pow(16,2,100)) // 16^2 exceeds 100.
	fmt.Println()
	deferFunc()
	fmt.Println()
	getOS()
}