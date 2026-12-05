// Run from the repo root with:
//
//	go run ./day04 [--test]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

func parseInput(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}

	return lines, scanner.Err()
}

func patternGeneratesTarget(pattern string, target string) bool {
	if len(pattern) == 0 {
		return len(target) == 0
	}

	for x := range len(target) {
		if target[x] == '?' {
			continue
		}
		if target[x] != pattern[x%len(pattern)] {
			return false
		}
	}
	return true
}

type letterCount map[rune]int

func generateLettersCount(target string) letterCount {
	count := letterCount{}
	letters := []rune{}
	for _, letter := range target {
		count[letter]++
		if !slices.Contains(letters, letter) {
			letters = append(letters, letter)
		}
	}
	return count
}

func generateLettersSet(target string) []rune {
	r := []rune(target)
	slices.Sort(r)
	return slices.Compact(r) // removes consecutive duplicates, like Unix `uniq`
}

func buildPattern(target string, letters []rune) (string, bool) {
	var s []string
	s = append(s, "")

	memory := map[string]bool{}

	for len(s) > 0 {
		curr := s[0]
		s = s[1:]

		if memory[curr] {
			continue
		}
		memory[curr] = true

		// We found the pattern
		if patternGeneratesTarget(curr, target) {
			return curr, true
		}
		// We can't expand more
		if len(curr) == len(target) {
			continue
		}

		for _, letter := range letters {
			s = append(s, string(letter)+curr)
			s = append(s, curr+string(letter))
		}
	}

	return "", false
}

func smallestPatterLength(target string) int {
	letters := generateLettersSet(target)
	pattern, ok := buildPattern(target, letters)
	if !ok {
		log.Fatal("Could not generate a pattern")
	}
	return len(pattern)
}

func part1(lines []string) int {
	total := 0
	for _, target := range lines {
		score := smallestPatterLength(target)
		fmt.Println(target, score)
		total += score
	}
	return total
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	inputFile := "./day04/input"
	if *test {
		inputFile = "./day04/input_test"
	}
	lines, err := parseInput(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part1", part1(lines))
}
