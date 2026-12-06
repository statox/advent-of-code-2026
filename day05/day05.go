// Run from the repo root with:
//
//	go run ./day05 [--test]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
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

func applyToken(current int, token string) int {
	if len(token) == 1 {
		_, err := strconv.Atoi(token)
		if err != nil {
			log.Fatal(fmt.Errorf("parseToken - bad number %s", token))
		}

		s := strconv.Itoa(current) + token
		r, err := strconv.Atoi(s)
		if err != nil {
			log.Fatal(fmt.Errorf("parseToken - failed Atoi", token))
		}
		return r
	}

	if len(token) == 2 {
		if token[0] == '/' {
			n, err := strconv.Atoi(token[1:])
			if err != nil {
				log.Fatal(fmt.Errorf("parseToken - bad number %s", token))
			}
			return current / n
		}
		if token[0] == '*' {
			n, err := strconv.Atoi(token[1:])
			if err != nil {
				log.Fatal(fmt.Errorf("parseToken - bad number %s", token))
			}
			return current * n
		}

		log.Fatal(fmt.Errorf("parseToken - unexpected 2 letters token %s", token))
	}

	if len(token) == 3 {
		if token != "oct" {
			log.Fatal(fmt.Errorf("parseToken - unexpected 3 letters token %s", token))
		}

		oct := strconv.FormatInt(int64(current), 8) // 123 → "173"
		n, err := strconv.Atoi(oct)                 // "173" → 173
		if err != nil {
			log.Fatal(fmt.Errorf("parseToken - failed octal conversion %s", token))
		}

		return n
	}

	if len(token) == 4 {
		if token == "bksp" {
			if current < 10 {
				return 0
			}
			s := strconv.Itoa(current)
			r, err := strconv.Atoi(s[:len(s)-1])
			if err != nil {
				log.Fatal(fmt.Errorf("parseToken - failed parsing current valeur to string %i %s", current, token))
			}
			return r
		}

		if strings.Contains(token, "->") {
			s := strconv.Itoa(current)
			left, right, found := strings.Cut(token, "->") // split once, at the first separator
			if !found {
				log.Fatal(fmt.Errorf("parseToken - bad -> instruction %s", token))
			}
			s = strings.ReplaceAll(s, left, right)

			r, err := strconv.Atoi(s)
			if err != nil {
				log.Fatal(fmt.Errorf("parseToken - failed parsing current valeur to string %i %s", current, token))
			}

			return r
		}
		log.Fatal(fmt.Errorf("parseToken - unexpected 4 letters token %s", token))
	}

	log.Fatal(fmt.Errorf("parseToken - unexpected token %s", token))
	return -1
}

type node struct {
	val   int
	depth int
}

func part1(tokens []string) int {
	var s []node
	s = append(s, node{val: 0, depth: 0})

	results := map[int]bool{}
	for len(s) > 0 {
		curr := s[0]
		s = s[1:]

		if curr.depth == 3 {
			results[curr.val] = true
			continue
		}

		for _, token := range tokens {
			next := applyToken(curr.val, token)
			s = append(s, node{val: next, depth: curr.depth + 1})
		}
	}

	total := 0
	for n := range results {
		total += n
	}
	return total
}

func part2(tokens []string) int {
	var s []node
	s = append(s, node{val: 0, depth: 0})

	results := map[int]bool{}
	for len(s) > 0 {
		curr := s[0]
		s = s[1:]

		if results[curr.val] {
			continue
		}
		results[curr.val] = true

		for _, token := range tokens {
			next := applyToken(curr.val, token)
			if next > 9999 {
				next = curr.val
			}
			s = append(s, node{val: next, depth: curr.depth + 1})
		}
	}

	total := 0
	for n := range results {
		total += n
	}
	return total
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	inputFile := "./day05/input"
	if *test {
		inputFile = "./day05/input_test"
	}
	lines, err := parseInput(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	input := lines[0]

	var tokens []string
	for _, f := range strings.Fields(input) {
		tok := strings.Trim(f, "[]") // removes any '[' or ']' chars from both ends
		tokens = append(tokens, tok)
	}

	fmt.Println("Part1", part1(tokens))
	fmt.Println("Part2", part2(tokens))
}
