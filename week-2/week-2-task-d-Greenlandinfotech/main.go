package main

import (
	"fmt"
	"math"
)

// 1. Variables declaration and use of operators

var marketFirstname string = "Immaculate"
var age int = 10

func runMarketProgram() {

	lastname := "Ayodele"
	age := 10

	fmt.Printf("My name is %v %v and I am %v years old\n", marketFirstname, lastname, age)

	// Market story for variable declaration, assignment, initialization, and application of operators

	ricePrice := 10000
	beansPrice := 3000

	cashAtHand := 40000
	tomatoPrice := 3000

	breadPrice := 2000
	numberOfBread := 2

	numberOfChildren := 2

	// Comparison variables
	plannedBudget := 50000

	// Logical Variables
	riceAvailable := true
	chickenAvailable := false

	marketOpen := true

	// Arithmetic Operators
	totalCost := ricePrice + beansPrice + tomatoPrice + (breadPrice * numberOfBread)

	// Subtraction
	remainingCash := plannedBudget - totalCost

	// Multiplication
	totalBreadCost := breadPrice * numberOfBread

	// Division
	costPerChild := totalCost / numberOfChildren

	// Comparison Operators
	isWithinBudget := totalCost <= plannedBudget
	isOverBudget := totalCost > plannedBudget
	isUnderBudget := totalCost < plannedBudget

	// Logical Operators
	canBuyRiceAndChicken := riceAvailable && chickenAvailable
	canBuyRiceOrChicken := riceAvailable || chickenAvailable
	isMarketClosed := !marketOpen

	// Modulo Operator
	remainingMoney := cashAtHand % totalCost

	// Output
	fmt.Printf("Total cost of items: %v\n", totalCost)
	fmt.Printf("Remaining cash after purchase: %v\n", remainingCash)
	fmt.Printf("Total cost of bread: %v\n", totalBreadCost)
	fmt.Printf("Cost per child: %v\n", costPerChild)

	fmt.Printf("Is the total cost within the planned budget? %v\n", isWithinBudget)
	fmt.Printf("Is the total cost over the planned budget? %v\n", isOverBudget)
	fmt.Printf("Is the total cost under the planned budget? %v\n", isUnderBudget)

	fmt.Printf("Can I buy both rice and chicken? %v\n", canBuyRiceAndChicken)
	fmt.Printf("Can I buy either rice or chicken? %v\n", canBuyRiceOrChicken)

	fmt.Printf("Is the market closed? %v\n", isMarketClosed)

	fmt.Printf("Remaining money after purchase: %v\n", remainingMoney)

	if isWithinBudget {
		fmt.Println("I can proceed with the purchase.")
	} else {
		fmt.Println("I need to reconsider my purchase or find cheaper alternatives.")
	}

	// Call the algorithm function
	runLowestNumberProgram()
}

// Function that returns the sum of the two lowest positive numbers
func sumTwoLowestNumbers(numbers []int) int {

	// Step 1:
	// Declare variables to hold the smallest and second smallest numbers
	smallest := math.MaxInt
	secondSmallest := math.MaxInt

	// Step 2:
	// Loop through the array
	for _, number := range numbers {

		// Step 3:
		// Find the first least number
		if number < smallest {
			secondSmallest = smallest
			smallest = number

			// Step 4:
			// Find the second least number
		} else if number < secondSmallest {
			secondSmallest = number
		}
	}

	// Step 5 & 6:
	// Sum the two least numbers and return the result
	return smallest + secondSmallest
}

func runLowestNumberProgram() {

	numbers := []int{15, 8, 22, 4, 10, 2}

	result := sumTwoLowestNumbers(numbers)

	fmt.Println("Sum of the two lowest numbers:", result)

	// 2. Primitive Data Types
	var isReady bool = true
	isEmpty := false
	fmt.Println(isReady && !isEmpty) // true

}
