package main

import "example.com/math"

func main() {
	result := math.Add(1, 2)
	println(result)
}

func calculate(a, b int) int {
	return math.Multiply(a, b)
}
