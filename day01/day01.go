// Run from the repo root with:
//
//	go run ./day01 [--test]

package main

import (
	"bufio"
	"cmp"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func parseInput(path string) []int {
	file, err := os.Open(path)

	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	var nums []int
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			log.Fatalf("bad number %q: %v", line, err)
		}
		nums = append(nums, n)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return nums
}

type valCount struct {
	val   int
	count int
}

func mult(vals []valCount) int {
	prod := 1
	for _, val := range vals {
		prod *= val.val
	}
	return prod
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	inputFile := "./day01/input"
	if *test {
		inputFile = "./day01/input_test"
	}
	input := parseInput(inputFile)

	counts := map[int]int{}
	for _, val := range input {
		_, ok := counts[val]

		if ok {
			counts[val] += 1
		} else {
			counts[val] = 1
		}
	}

	pairs := make([]valCount, 0, len(counts))
	for val, count := range counts {
		pairs = append(pairs, valCount{val: val, count: count})
	}

	slices.SortFunc(pairs, func(a, b valCount) int {
		return cmp.Compare(b.count, a.count) // b before a = descending
	})

	fmt.Println("Part1:", mult(pairs[:3]))
	fmt.Println("Part2:", mult(pairs[len(pairs)-3:]))
}
