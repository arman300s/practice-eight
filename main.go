package main

import "fmt"

func main() {
	fmt.Println("practice-8 demo")
	fmt.Printf("Add(2, 3) = %d\n", Add(2, 3))
	fmt.Printf("Subtract(7, 4) = %d\n", Subtract(7, 4))

	result, err := Divide(10, 2)
	if err != nil {
		fmt.Printf("Divide error: %v\n", err)
		return
	}
	fmt.Printf("Divide(10, 2) = %d\n", result)
}
