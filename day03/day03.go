// Run from the repo root with:
//
//	go run ./day03 [--test]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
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

func part1(g []string) int {
	H := len(g)
	W := len(g[0])

	total := 0
	for y, line := range g {
		for x := range line {
			if g[y][x] == '.' {
				continue
			}

			for x2 := x + 1; x2 < W; x2++ {
				if g[y][x2] == '.' {
					continue
				}

				distance := x2 - x
				if y+distance >= H {
					continue
				}

				bottomLeft := g[y+distance][x]
				bottomRight := g[y+distance][x2]

				if bottomLeft == '#' && bottomRight == '#' {
					total++
				}
			}
		}
	}

	return total
}

func part2(g []string) int {
	H := len(g)
	W := len(g[0])

	total := 0
	for y, line := range g {
		for x := range line {
			if g[y][x] == '.' {
				continue
			}

			for x2 := x + 1; x2 < W; x2++ {
				for y2 := y; y2 < W; y2++ {
					if g[y2][x2] == '.' {
						continue
					}

					distanceX := x2 - x
					distanceY := y2 - y

					bottomLeftX := x - distanceY
					bottomLeftY := y + distanceX

					bottomRightX := bottomLeftX + distanceX
					bottomRightY := bottomLeftY + distanceY
					if bottomRightX < 0 || bottomRightX >= W || bottomRightY < 0 || bottomRightY >= H || bottomLeftX < 0 || bottomLeftX >= W || bottomLeftY < 0 || bottomLeftY >= H {
						continue
					}

					bottomLeft := g[bottomLeftY][bottomLeftX]
					bottomRight := g[bottomRightY][bottomRightX]

					if bottomLeft == '#' && bottomRight == '#' {
						total++
					}
				}
			}
		}
	}

	return total
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	inputFile := "./day03/input"
	if *test {
		inputFile = "./day03/input_test"
	}

	g, err := parseInput(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part1", part1(g))
	fmt.Println("Part2", part2(g))
}
