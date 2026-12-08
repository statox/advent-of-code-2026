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

type Point struct{ X, Y int }

func addPoints(p1 Point, p2 Point) Point { return Point{p1.X + p2.X, p1.Y + p2.Y} }
func middle(p1 Point, p2 Point) Point {
	sum := addPoints(p1, p2)
	return Point{sum.X / 2, sum.Y / 2}
}

type instruction struct {
	action string
	point  Point
	from   string
	n1     string
	n2     string
}

type rawInstructions map[string][]instruction

func buildInstructions(input []string) rawInstructions {
	instructions := rawInstructions{}
	for _, line := range input {
		switch {
		case strings.Contains(line, "is at"):
			left, right, found := strings.Cut(line, " is at ")
			if !found {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'is at' %s", line))
			}
			name := left
			xStr, yStr, found := strings.Cut(right, ",")
			if !found {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'is at coordinates' %s", line))
			}
			x, err := strconv.Atoi(xStr)
			if err != nil {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'is at x' %s", xStr))
			}
			y, err := strconv.Atoi(yStr)
			if err != nil {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'is at y' %s", yStr))
			}
			instructions[name] = append(instructions[name], instruction{action: "is_at", point: Point{x, y}})
		case strings.Contains(line, "from"):
			words := strings.Fields(line)
			if len(words) != 5 {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'from' %s", line))
			}
			name := words[0]
			from := words[4]

			translationStr := words[2]
			xStr, yStr, found := strings.Cut(translationStr, ",")
			if !found {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'from coordinates' %s", line))
			}
			x, err := strconv.Atoi(xStr)
			if err != nil {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'from x' %s", xStr))
			}
			y, err := strconv.Atoi(yStr)
			if err != nil {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'from y' %s", yStr))
			}
			instructions[name] = append(instructions[name], instruction{action: "from", point: Point{x, y}, from: from})
			instructions[from] = []instruction{}

		case strings.Contains(line, "between"):
			words := strings.Fields(line)
			if len(words) != 6 {
				log.Fatal(fmt.Errorf("buildInstructions - Error parsing 'between' %s", line))
			}
			name := words[0]
			n1 := words[3]
			n2 := words[5]
			instructions[name] = append(instructions[name], instruction{action: "between", n1: n1, n2: n2})
			instructions[n1] = []instruction{}
			instructions[n2] = []instruction{}
		default:
			log.Fatal(fmt.Errorf("buildInstructions - unexpected line %s", line))
		}
	}
	return instructions
}

type pointsMap map[string]Point

func part1(instructions rawInstructions, node string) Point {
	fmt.Println("find", node)
	pmap := pointsMap{}
	for node := range instructions {
		if instructions[node][0].action == "is_at" {
			pmap[node] = instructions[node][0].point
		}
	}
	// fmt.Println(pmap)

	var _find func(node string, path []string) (Point, bool)
	_find = func(node string, path []string) (Point, bool) {
		// fmt.Println("  _find", node, path)
		if _, placed := pmap[node]; placed {
			// fmt.Println("    already placed")
			return pmap[node], true
		}

		for _, inst := range instructions[node] {
			// fmt.Println("    node instructions", inst.action)
			if inst.action == "from" {
				// fmt.Println("    from", inst.from, inst.point)

				anchor, found := _find(inst.from, append(path, node))
				if !found {
					continue
				}
				newPos := addPoints(anchor, inst.point)

				return newPos, true
			}

			if inst.action == "between" {
				// fmt.Println("    between", inst.n1, inst.n2)

				n1, found := _find(inst.n1, append(path, node))
				if !found {
					continue
				}
				n2, found := _find(inst.n2, append(path, node))
				if !found {
					continue
				}
				newPos := middle(n1, n2)

				return newPos, true

				log.Fatal(fmt.Errorf("_find - not implemented %s", node))
			}
		}
		// fmt.Println("      Couldnt find", node)
		return Point{0, 0}, false
	}
	pos, found := _find(node, []string{})
	if !found {
		log.Fatal(fmt.Errorf("find - Could not find %s", node))
	}

	for node := range instructions {
		fmt.Println(node, pmap[node])
	}

	return pos
}

func part2(instructions rawInstructions) Point {
	pmap := pointsMap{}
	for node := range instructions {
		if instructions[node][0].action == "is_at" {
			pmap[node] = instructions[node][0].point
		}
	}
	// fmt.Println(pmap)

	var _find func(node string, path []string) (Point, bool)
	_find = func(node string, path []string) (Point, bool) {
		// fmt.Println("  _find", node, path)
		if _, placed := pmap[node]; placed {
			// fmt.Println("    already placed")
			return pmap[node], true
		}

		for _, inst := range instructions[node] {
			// fmt.Println("    node instructions", inst.action)
			if inst.action == "from" {
				// fmt.Println("    from", inst.from, inst.point)

				anchor, found := _find(inst.from, append(path, node))
				if !found {
					continue
				}
				newPos := addPoints(anchor, inst.point)

				pmap[node] = newPos
				return newPos, true
			}

			if inst.action == "between" {
				// fmt.Println("    between", inst.n1, inst.n2)

				n1, found := _find(inst.n1, append(path, node))
				if !found {
					continue
				}
				n2, found := _find(inst.n2, append(path, node))
				if !found {
					continue
				}
				newPos := middle(n1, n2)

				pmap[node] = newPos
				return newPos, true

				log.Fatal(fmt.Errorf("_find - not implemented %s", node))
			}
		}
		// fmt.Println("      Couldnt find", node)
		return Point{0, 0}, false
	}

	stack := make([]string, 0, len(instructions))
	for node := range instructions {
		stack = append(stack, node)
	}

	_find("SHOVEL", []string{})
	fmt.Println("After finding shovel, pmap: vvvvvvvvv")
	for node := range instructions {
		fmt.Println(node, pmap[node])
	}
	fmt.Println("After finding shovel, pmap: ^^^^^^^^")

	block := 0
	missingPositions := 1
	for missingPositions != 0 {
		missingPositions = 0
		for len(stack) > 0 {
			block++
			node := stack[0]
			stack = stack[1:]

			_, found := _find(node, []string{})
			if !found {
				missingPositions++
			}

		}
		fmt.Println("missingPositions", missingPositions)
	}

	fmt.Println("After finding all, pmap: vvvvvvvvv")
	for node := range instructions {
		fmt.Println(node, pmap[node])
	}
	fmt.Println("After finding all, pmap: ^^^^^^^^")

	return pmap["X"]
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	search := flag.String("search", "", "name of the node to search for (required)")
	flag.Parse()

	if *search == "" {
		fmt.Fprintln(os.Stderr, "missing required flag: --search")
		flag.Usage()
		os.Exit(2)
	}

	inputFile := "./day07/input"
	if *test {
		inputFile = "./day07/input_test"
	}
	lines, err := parseInput(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	instructions := buildInstructions(lines)
	fmt.Println("== Instructions")
	for node := range instructions {
		fmt.Println(node, instructions[node])
	}

	// fmt.Println("\n== Part1")
	// fmt.Println(*search, part1(instructions, *search))
	fmt.Println("\n== Part2")
	fmt.Println(*search, part2(instructions))

}
