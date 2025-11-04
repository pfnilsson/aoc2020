package day01

import (
	"aoc2020/shared"
	"fmt"
	"log"
)

const targetSum = 2020

func findSumComponents(numbers []int, target int, quantity int) ([]int, error) {
	if quantity <= 0 {
		return nil, fmt.Errorf("no components found")
	}

	if quantity == 1 {
		for _, number := range numbers {
			if number == target {
				return []int{number}, nil
			}
		}
		return nil, fmt.Errorf("no components found")
	}

	for i, number := range numbers {
		components, err := findSumComponents(numbers[i+1:], target-number, quantity-1)
		if err != nil {
			continue
		}

		return append([]int{number}, components...), nil
	}

	return nil, fmt.Errorf("no components found")
}

func solve(numbers []int, target int, quantity int) (int, error) {
	components, err := findSumComponents(numbers, target, quantity)
	if err != nil {
		return 0, err
	}

	product := 1
	for _, component := range components {
		product *= component
	}

	return product, nil
}

func part1(numbers []int) {
	product, err := solve(numbers, targetSum, 2)
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	fmt.Printf("Part 1: %v\n", product)
}

func part2(numbers []int) {
	product, err := solve(numbers, targetSum, 3)
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	fmt.Printf("Part 2: %v\n", product)
}

func Run() {
	numbers, err := shared.ReadFileByLineToInt("days/day01/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	part1(numbers)
	part2(numbers)
}
