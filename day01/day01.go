// Run from the repo root with:
//
//	go run ./day01
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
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

func part1(counts map[int]int) int {
	var max_count, max_val int
	var max1_count, max1_val int
	var max2_count, max2_val int

	for val, count := range counts {
		if count > max_count {
			max2_count = max1_count
			max2_val = max1_val

			max1_count = max_count
			max1_val = max_val

			max_count = count
			max_val = val
		} else if count > max1_count {
			max2_count = max1_count
			max2_val = max1_val

			max1_count = count
			max1_val = val
		} else if count > max2_count {
			max2_count = count
			max2_val = val
		}
	}

	return max_val * max1_val * max2_val
}

func part2(counts map[int]int) int {
	var min_count, min_val int = math.MaxInt, math.MaxInt
	var min1_count, min1_val int = math.MaxInt, math.MaxInt
	var min2_count, min2_val int = math.MaxInt, math.MaxInt

	for val, count := range counts {
		if count < min_count {
			min2_count = min1_count
			min2_val = min1_val

			min1_count = min_count
			min1_val = min_val

			min_count = count
			min_val = val
		} else if count < min1_count {
			min2_count = min1_count
			min2_val = min1_val

			min1_count = count
			min1_val = val
		} else if count < min2_count {
			min2_count = count
			min2_val = val
		}
	}

	return min_val * min1_val * min2_val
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

	fmt.Println("Part1:", part1(counts))
	fmt.Println("Part2:", part2(counts))
}
