package main

import "fmt"


var name string = "John Doe"
var othersName = "Jane Smith" // Type inference
var surename, nickname string = "Doe", "Johnny" // Multiple variable declaration
var petName = "Buddy" // Type inference with initialization
var age int = 30
var isStudent bool = false
var height float64 = 1.75
var hobbies []string = []string{"Reading", "Traveling", "Cooking"}
var address struct {
	street string
	city   string
	zip    int
} = struct {
	street string
	city   string
	zip    int
}{
	street: "123 Main St",
	city:   "Anytown",
	zip:    12345,
}

func printingTest() {
	fmt.Println("Name:", name)
	fmt.Println("Other's Name:", othersName)
	fmt.Println("Surename:", surename)
	fmt.Println("Nickname:", nickname)
	fmt.Println("Pet Name:", petName)
	fmt.Println("Age:", age)
	fmt.Println("Is Student:", isStudent)
	fmt.Println("Height:", height)
	fmt.Println("Hobbies:", hobbies)
	fmt.Printf("Address: %s, %s, %d\n", address.street, address.city, address.zip)
}
