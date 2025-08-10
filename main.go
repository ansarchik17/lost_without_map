package main

import "fmt"

func main() {
	result := []int{1, 2, 3}
	fmt.Println(Maps(result))
}

func Maps(x []int) []int {
	result := make([]int, len(x))
	for i, value := range x {
		result[i] = value * 2
	}
	return result
}
