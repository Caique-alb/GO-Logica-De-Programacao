package main

import (
	"fmt"
)

func main() {
	//boll (true/false)
	fmt.Printf("Type: %T - Value: %v\n", true, true)

	//string - sequencia de bytes
	fmt.Printf("Type: %T - Value: %v\n", "caique", "caique")

	//
	fmt.Printf("Type: %T - Value: %v\n", 1, 1)
	fmt.Printf("Type: %T - Value: %v\n", "1", "1")
	fmt.Printf("Type: %T - Value: %v\n", 1.233, 1.233)
	
}
