package main

// Coordinates follow the grid[y][x] convention: X is the column, Y is the row,
// and Y grows downward. n is the side length of the square grid (len(grid)).

type Point struct{ X, Y int }

// A Transform maps a coordinate in an n×n grid to its new coordinate.
type Transform func(p Point, n int) Point

// rotateCW rotates 90° clockwise: the top-left corner moves to the top-right.
func rotateCW(p Point, n int) Point { return Point{n - 1 - p.Y, p.X} }

// rotateCCW rotates 90° counter-clockwise: the top-left corner moves to the bottom-left.
func rotateCCW(p Point, n int) Point { return Point{p.Y, n - 1 - p.X} }

// flipH mirrors left ↔ right (columns swap, rows stay).
func flipH(p Point, n int) Point { return Point{n - 1 - p.X, p.Y} }

// flipV mirrors top ↔ bottom (rows swap, columns stay).
func flipV(p Point, n int) Point { return Point{p.X, n - 1 - p.Y} }

// compose applies the transforms left to right.
func compose(ts ...Transform) Transform {
	return func(p Point, n int) Point {
		for _, t := range ts {
			p = t(p, n)
		}
		return p
	}
}

// apply returns a new grid with every cell moved by t.
func apply(grid [][]int, t Transform) [][]int {
	n := len(grid)
	out := make([][]int, n)
	for i := range out {
		out[i] = make([]int, n)
	}
	for y := range n {
		for x := range n {
			q := t(Point{x, y}, n)
			out[q.Y][q.X] = grid[y][x]
		}
	}
	return out
}
