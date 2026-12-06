// Run from the repo root with:
//
//	go run ./day06 [--test]
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type graph map[int]map[int]bool
type input struct {
	graph   graph
	edges   []int
	corners []int
}

func parseInput(path string) input {
	file, err := os.Open(path)
	if err != nil {
		log.Fatal("Couldnt read input")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	g := graph{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		left, right, found := strings.Cut(line, "-")
		if !found {
			log.Fatal(fmt.Errorf("parseToken - Couldn't split on -", line))
		}

		from, err := strconv.Atoi(left)
		if err != nil {
			log.Fatal(fmt.Errorf("parseToken - Invalid first node", line))
		}

		f := func(c rune) bool {
			return c == ','
		}
		destinations := strings.FieldsFunc(right, f)

		for _, destination := range destinations {
			to, err := strconv.Atoi(destination)
			if err != nil {
				log.Fatal("Error parsing it")
			}
			if g[from] == nil {
				g[from] = map[int]bool{}
			}
			if g[to] == nil {
				g[to] = map[int]bool{}
			}
			g[from][to] = true
			g[to][from] = true
		}
	}

	var corners []int
	var edges []int
	for node := range g {
		if len(g[node]) == 2 {
			corners = append(corners, node)
		}
		if len(g[node]) == 3 {
			edges = append(edges, node)
		}
	}
	fmt.Println("edges", len(edges), edges)
	fmt.Println("corners", len(corners), corners)

	return input{graph: g, edges: edges, corners: corners}
}

func part1(input input) (int, [][]int) {
	graph, edges, corners := input.graph, input.edges, input.corners
	fmt.Println(graph, edges, corners)

	W := len(input.edges)/4 + 2 // each size has a quarter of the edges + 2 corners
	fmt.Println("W", W)

	grid := make([][]int, W)
	for i := range grid {
		grid[i] = make([]int, W)
	}
	fmt.Println("grid", grid)

	// 1. Create a line
	// Get a corner and set it in 0,0
	root := input.corners[0]
	grid[0][0] = root
	fmt.Println("root", root)

	// Get the 2 connections and put them in the top left corner of the grid
	ns := slices.Collect(maps.Keys(graph[root]))
	if len(ns) != 2 {
		log.Fatalf("expected 2 neighbours for %d, got %v", root, ns)
	}
	a, b := ns[0], ns[1]
	grid[0][1] = a
	grid[1][0] = b

	// Find the edges on the top until the top right corner
	curr := a
	seen := map[int]bool{}
	seen[root] = true
	seen[curr] = true
	found := false
	i := 1
	for !found {
		grid[0][i] = curr
		i++

		prev := curr
		for n := range graph[curr] {
			if !slices.Contains(edges, n) && !slices.Contains(corners, n) {
				continue
			}
			if seen[n] {
				continue
			}
			seen[n] = true
			curr = n
			break // take one and stop
		}

		if slices.Contains(corners, curr) {
			fmt.Println(curr)
			found = true
		}

		if prev == curr {
			log.Fatal("Couldn't change curr")
		}
	}
	grid[0][W-1] = curr

	// Find the edges on the left until the bottom left corner
	curr = b
	seen[curr] = true
	found = false
	i = 1
	for !found {
		grid[i][0] = curr
		i++

		prev := curr
		for n := range graph[curr] {
			if !slices.Contains(edges, n) && !slices.Contains(corners, n) {
				continue
			}
			if seen[n] {
				continue
			}
			seen[n] = true
			curr = n
			break // take one and stop
		}

		if slices.Contains(corners, curr) {
			fmt.Println(curr)
			found = true
		}

		if prev == curr {
			log.Fatal("Couldn't change curr")
		}
	}
	grid[W-1][0] = curr

	fmt.Println(grid)

	// Fill the rest of the grid
	for y := 1; y < W; y++ {
		for x := 1; x < W; x++ {
			top := grid[y-1][x]
			left := grid[y][x-1]
			topLeft := grid[y-1][x-1]

			topConnections := graph[top]
			leftConnections := graph[left]

			choice, matches := 0, 0
			for candidate := range leftConnections {
				if topConnections[candidate] && candidate != topLeft {
					choice = candidate
					matches++
				}
			}
			if matches != 1 {
				log.Fatalf("(%d,%d): expected 1 candidate, got %d", x, y, matches)
			}
			grid[y][x] = choice
			seen[choice] = true
		}
	}

	middleX := W / 2
	middleY := W / 2
	res := grid[middleY][middleX]
	return res, grid
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	inputFile := "./day06/input"
	if *test {
		inputFile = "./day06/input_test"
	}
	input := parseInput(inputFile)
	part1Result, grid := part1(input)
	fmt.Println(grid)
	fmt.Println("Part1", part1Result)

	// Example matrix transforms (see matrix.go)
	n := len(grid)
	fmt.Println("(0,0) after rotateCW:", rotateCW(Point{0, 0}, n)) // where a single coordinate ends up
	fmt.Println("rotateCW:", apply(grid, rotateCW))                // the whole grid, rotated
	fmt.Println("rotateCW then flipH:", apply(grid, compose(rotateCW, flipH)))
}
