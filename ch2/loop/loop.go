package main

import "fmt"

func main() {
	// Go has only 1 looping construct. ie For loop
	// this is how a basic for loop works i=>0 to 4
	for i := 0; i < 5; i++ {
		fmt.Println("i :",i)
	}

	// traversing over a slice using for loop, with value and index.
	// range here gives index and value at index, it gives 2 values rather than just 1.
	var intSlice []int = []int{10,20,30,40}
	for i,r := range(intSlice){
		fmt.Printf("index : %d , value : %d \n",i,r)
	}

	// sun of first 10 natural numbers using for loop in go
	sum := 0
	for i:=1;i<=10;i++{
		sum += i
	}
	fmt.Println("Sum of first 10 natural numbers is",sum)

	// in this for loop , the init and post statements are optional.
	// in this particular instance, it can also serve as a while loop.
	// same as while age < 18 
	// even the conditional is optional for {} is a forever statement.
	age := 10

	for age < 18 {
		age += 1
		fmt.Println("Age is now inc by 1, till 18",age)
	}

	// dont run this, its for your own good.
	// for{
	// 	fmt.Println("Forever! But why did you run it ?")
	// }
}