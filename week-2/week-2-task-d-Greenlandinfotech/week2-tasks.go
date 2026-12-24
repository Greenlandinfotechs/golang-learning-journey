package main

import (
	"errors"
	"fmt"
	"os"
)

// ===============================
// GLOBAL VARIABLES
// ===============================

// var declaration style
var firstname string = "Emmanuel"
var active bool // zero value = false

// ===============================
// CUSTOM TYPES
// ===============================

// Type alias
type CelsiusAlias = float64

// Custom type
type Celsius float64
type Fahrenheit float64

// Struct
type User struct {
	Name  string
	Score int
}

// Method on custom type
func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

// ===============================
// BASIC FUNCTIONS
// ===============================

func add(a, b int) int {
	return a + b
}

// Multiple return values
func divide(a, b float64) (float64, error) {

	if b == 0 {
		return 0, errors.New("division by zero")
	}

	return a / b, nil
}

// Variadic function
func sum(nums ...int) int {

	total := 0

	for _, n := range nums {
		total += n
	}

	return total
}

// Callback function
func apply(nums []int, fn func(int) int) []int {

	result := make([]int, len(nums))

	for i, n := range nums {
		result[i] = fn(n)
	}

	return result
}

// Returning function
func multiplier(factor int) func(int) int {

	return func(x int) int {
		return x * factor
	}
}

// Closure
func counter() func() int {

	count := 0

	return func() int {
		count++
		return count
	}
}

// Recursion
func factorial(n int) int {

	if n == 0 {
		return 1
	}

	return n * factorial(n-1)
}

// Panic and recover
func safeDivide(a, b int) (result int, err error) {

	defer func() {

		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()

	if b == 0 {
		panic("cannot divide by zero")
	}

	return a / b, nil
}

// Pointer semantics
func updateScore(u *User, points int) {
	u.Score += points
}

// Value semantics
func double(n int) {
	n = n * 2
	fmt.Println("Inside double function:", n)
}

// Defer example
func demoDefer() {

	defer fmt.Println("third")
	defer fmt.Println("second")
	defer fmt.Println("first")

	fmt.Println("Executing defer demo...")
}

// File example using defer
func readFile(path string) {

	f, err := os.Open(path)

	if err != nil {
		fmt.Println("File error:", err)
		return
	}

	defer f.Close()

	fmt.Println("File opened successfully")
}

// ===============================
// MAIN FUNCTION
// ===============================

func main() {

	// ===============================
	// SHORT VARIABLE DECLARATION
	// ===============================

	lastname := "Ayodele"
	age := 35

	fmt.Printf("My name is %s %s and I am %d years old\n", firstname, lastname, age)

	// ===============================
	// BOOLEAN
	// ===============================

	isReady := true
	isEmpty := false

	fmt.Println("Boolean Result:", isReady && !isEmpty)

	// ===============================
	// NUMERIC TYPES
	// ===============================

	var a int8 = 127
	var b int16 = 32767
	var c int32 = 2147483647
	var d int64 = 9223372036854775807
	var e int = 42

	var f uint8 = 255
	var g uint32 = 4294967295

	var h float32 = 3.14
	var i float64 = 3.141592653589793

	var j complex64 = 3 + 4i
	var k complex128 = 2.5 + 1.5i

	fmt.Println(a, b, c, d, e)
	fmt.Println(f, g)
	fmt.Println(h, i)
	fmt.Println(j, k)

	// ===============================
	// STRING OPERATIONS
	// ===============================

	greeting := "Hello, Emmanuel"

	fmt.Println(len(greeting))
	fmt.Println(greeting[0])
	fmt.Println(string(greeting[0]))
	fmt.Println(greeting[7:16])

	full := "Hello" + ", " + "World"

	message := `Dear Emmanuel,
Welcome to Week 2.`

	score := 95

	result := fmt.Sprintf("Student: %s, Score: %d", firstname, score)

	fmt.Println(full)
	fmt.Println(message)
	fmt.Println(result)

	// ===============================
	// RUNES
	// ===============================

	letter := 'A'

	fmt.Println(letter)
	fmt.Println(string(letter))
	naira := '\u20A6'

	fmt.Printf("Symbol: %c, Code point: %d\n", naira, naira)
	word := "h\u00e9llo"

	for i, r := range word {
		fmt.Printf("index %d: %c\n", i, r)
	}

	// ===============================
	// OPERATORS
	// ===============================

	sumValue := 10 + 3
	diff := 10 - 3
	product := 10 * 3
	quotient := 10 / 3
	remainder := 10 % 3

	fmt.Println(sumValue, diff, product, quotient, remainder)

	fmt.Println(10 == 10)
	fmt.Println(10 != 5)
	fmt.Println(10 > 5)
	fmt.Println(10 <= 10)

	fmt.Println(true && false)
	fmt.Println(true || false)
	fmt.Println(!true)

	// Assignment shorthand
	x := 5

	x += 3
	x -= 1
	x *= 2
	x++
	x--

	fmt.Println("x =", x)

	// ===============================
	// CUSTOM TYPES
	// ===============================

	var temp CelsiusAlias = 37.5

	fmt.Println("Alias:", temp)

	body := Celsius(37.5)

	fmt.Println("Fahrenheit:", body.ToFahrenheit())

	// ===============================
	// CONDITIONALS
	// ===============================

	if score >= 90 {
		fmt.Println("Grade A")
	} else if score >= 80 {
		fmt.Println("Grade B")
	} else {
		fmt.Println("Grade C")
	}

	if x := score * 2; x > 150 {
		fmt.Println("High:", x)
	}

	// ===============================
	// SWITCH
	// ===============================

	operator := "+"

	switch operator {

	case "+":
		fmt.Println("addition")

	case "-":
		fmt.Println("subtraction")

	case "*", "/":
		fmt.Println("multiply or divide")

	default:
		fmt.Println("unknown operator")
	}

	switch {

	case score >= 90:
		fmt.Println("Excellent")

	case score >= 80:
		fmt.Println("Very Good")

	default:
		fmt.Println("Needs Improvement")
	}

	// ===============================
	// FOR LOOPS
	// ===============================

	for i := 0; i < 5; i++ {
		fmt.Println("Loop:", i)
	}

	n := 1

	for n < 100 {
		n *= 2
		fmt.Println("n =", n)
	}

	for {
		fmt.Println("Infinite loop stopped")
		break
	}

	nums := []int{10, 20, 30}

	for index, value := range nums {
		fmt.Printf("nums[%d] = %d\n", index, value)
	}

	for _, value := range nums {
		fmt.Println("Value:", value)
	}

	// break and continue
	for i := 0; i < 10; i++ {

		if i == 3 {
			continue
		}

		if i == 7 {
			break
		}

		fmt.Println(i)
	}

	// ===============================
	// FUNCTIONS
	// ===============================

	fmt.Println("Add:", add(5, 3))

	answer, err := divide(10, 2)

	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Division:", answer)
	}

	fmt.Println("Variadic Sum:", sum(1, 2, 3, 4, 5))

	numbers := []int{1, 2, 3}

	fmt.Println("Spread Slice:", sum(numbers...))

	// Returning functions
	doubleValue := multiplier(2)
	tripleValue := multiplier(3)

	fmt.Println(doubleValue(5))
	fmt.Println(tripleValue(5))

	// Callback
	doubled := apply(nums, func(n int) int {
		return n * 2
	})

	fmt.Println(doubled)

	// Closure
	c1 := counter()

	fmt.Println(c1())
	fmt.Println(c1())
	fmt.Println(c1())

	c2 := counter()

	fmt.Println(c2())

	// Recursion
	fmt.Println("Factorial:", factorial(5))

	// Panic and recover
	result2, err := safeDivide(10, 0)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println(result2)
	}

	// ===============================
	// POINTER VS VALUE SEMANTICS
	// ===============================

	value := 10

	double(value)

	fmt.Println("Outside function:", value)

	user := User{
		Name:  "Emmanuel",
		Score: 80,
	}

	updateScore(&user, 15)

	fmt.Println("Updated Score:", user.Score)

	// Nil pointer check
	var p *int

	if p != nil {
		fmt.Println(*p)
	} else {
		fmt.Println("Pointer is nil")
	}

	// ===============================
	// DEFER
	// ===============================

	demoDefer()

	// ===============================
	// FILE HANDLING
	// ===============================

	readFile("example.txt")

	// Run the market and operators examples from main.go as well.
	runMarketProgram()
}
