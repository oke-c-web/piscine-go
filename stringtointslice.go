package main

import (
	"fmt"
	"piscine"
)

func StringToIntSlice(str string) []int {

	var result []int

	for _, r := range str {

		result = append(result, int(r))
	}

	return result
}
func main() {
	fmt.Println(piscine.StringToIntSlice("A quick brown fox jumps over the lazy dog"))
	fmt.Println(piscine.StringToIntSlice("Converted this string into an int"))
	fmt.Println(piscine.StringToIntSlice("hello THERE"))
}
