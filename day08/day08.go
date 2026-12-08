// Run from the repo root with:
//
//	go run ./day07 [--test]
package main

import (
	"flag"
	"fmt"
)

func part1(seed string, pStart, pLength int) string {
	stack := []rune{}
	for _, letter := range seed {
		stack = append(stack, letter)
	}

	fmt.Println("Start with", string(stack))

	i := 0
	for len(stack) < pStart+pLength {
		i++
		for j := i - 1; j >= 0; j-- {
			stack = append(stack, stack[i+j-1])
		}
		fmt.Println(len(stack))
	}

	res := stack[pStart-1 : pStart-1+pLength]
	return string(res)
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	seed := "cnksbfmp"
	pStart := 1315
	pLength := 16

	if *test {
		seed = "abcde"
		pStart = 60
		pLength = 8
	}

	res1 := part1(seed, pStart, pLength)
	fmt.Println(string(res1))
}
