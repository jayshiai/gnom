package main

import "fmt"

func main() {
	result := add(1, 2)
	fmt.Println(result)
}

func add(a, b int) int {
	return a + b
}

func multiply(a, b int) int {
	return a * b
}

type Calculator struct {
	value int
}

func (c *Calculator) Add(n int) {
	c.value += n
}

func (c *Calculator) Value() int {
	return c.value
}
