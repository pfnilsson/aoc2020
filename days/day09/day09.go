package day09

import (
	"fmt"
	"log"

	"aoc2020/shared"
)

const preamble = 5

type combination struct {
	a int
	b int
}

func newCombination(a int, b int) combination {
	return combination{a: a, b: b}
}

func (c combination) sum() int {
	return c.a + c.b
}

func combinations(numbers []int) []combination {
	var combos []combination

	for i := 0; i < len(numbers); i++ {
		for j := i + 1; j < len(numbers); j++ {
			combos = append(combos, newCombination(numbers[i], numbers[j]))
		}
	}
	return combos
}

func Run() {
	numbers, err := shared.ReadFileByLineToInt("days/day09/input.txt")
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}
	stack := numbers[:preamble]

	for i, num := range numbers {
		if i <= preamble {
			continue
		}
	}
	fmt.Println(stack)
}
