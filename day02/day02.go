// Run from the repo root with:
//
//	go run ./day02 [--test]
package main

import (
	"flag"
	"fmt"
)

type key struct {
	from, to rune
}

func buildTransitions() map[key]int {
	order := "roygbv"

	transitions := map[key]int{}

	for i, c1 := range order {
		for j, c2 := range order {
			if j <= i {
				j += len(order)
			}
			cost := j - i
			transitions[key{c1, c2}] = cost
		}
	}

	return transitions
}

func part1(program string, transitions map[key]int) int {
	current := 'r'

	total := 0
	for _, next := range program {
		cost := transitions[key{current, next}]
		current = next
		total += cost
	}

	return total
}

func part2(program string, transitions map[key]int) int {
	remaining := map[rune]int{}
	for _, color := range program {
		remaining[color]++
	}

	type choice struct {
		color rune
		score int
	}

	current := 'r'
	total := 0
	for len(remaining) > 0 {
		var best choice

		for color := range remaining {
			cost := transitions[key{current, color}]

			if cost <= best.score {
				continue
			}
			best = choice{
				color: color,
				score: cost,
			}
		}

		remaining[best.color]--
		if remaining[best.color] == 0 {
			delete(remaining, best.color)
		}
		current = best.color
		total += best.score
	}
	return total
}

func main() {
	test := flag.Bool("test", false, "use the test input")
	flag.Parse()

	program := "rgoogrovyrvrrgyorvrrgroryorvyvrrovyroggoogogoygrovyyogyoovogrvrorogyrogggygooyvvvgygvvygoogoorvoroyovorryorrryryvyygrvrvgrrgoyrgooyovvgggvyrrgoyrrgyvvryrgvyovryogrryrrovyrvoyroovrvgorygyyrgggooggyrryyyygovvoyoyrroryvoorygvgvrryyggrrrvggoovrovyyvgrrygvvygoyyygooyyrroyoyoogggyggyvryvyoggyryvrgoygrogyovvrryyrogrgyvyvoggyryyggyyyryvrgoyvyoygryygorgogygooyrrvggryyyvrrryogvyrgvyggyvyorggoygorrovyyryyyyrogryygvyyvggyvygyogyryoyvggrryorovyyvroyygvgvgryrygggyyyyvggogvgovrovoggvrgyogyvorvroroorrrrrrvryyyyoyvgrgoooggggogryyygrororyvygoorvvyoygyygoyvyygryryvvoooyorrgyovroyorygrrrgrooyooryvyyoogovyyvgrgyyryoroyrgryggvrvyygvggroggyyyrgyovooogyoogvgrroroogyvyryrrgrvoggoryygvvrooorvgyryyvrrrorvgvrygyoogvygyoooryoooyrogoyyovgvrryrgrgyggoygryyoyrggrvgrvyyyggvvrgrvvorvyoyrrooyooooyyoygryrrrgogoggorroovyggyvyygggyggoygovyyyogryyoyvrgyygyoooryyorygrvyvgyyoygyyyyyyovygoyrvygyyvvvvrgyorgyrvrgyryyyoovogggovvyvorrgrogrgorgvgyvygvgggogyrgrrvvyyrvgorgyvorgyryggvgoyvooygrvyrrvrrrvyvyovvyyvoyygyrryrororgrgorvyryoyryryrgyyrgyyyyryovygrrogyovrygyovggygrrvryrovyygrgvyrvgyrorrggvrgovyyoyvogryvg"
	if *test {
		program = "roygbvroygbvroygbv"
	}

	transitions := buildTransitions()
	fmt.Println("Part1:", part1(program, transitions))
	fmt.Println("Part2:", part2(program, transitions))
}
