package day06

import (
	"aoc2020/shared"
	"fmt"
	"log"
)

func countUniqueYes(group []string) int {
	seen := shared.NewSet[rune]()
	for _, form := range group {
		for _, question := range form {
			seen.Add(question)
		}
	}

	return seen.Size()
}

func countQuestionsAllYes(group []string) int {
	numberOfPeople := len(group)
	answerCounts := make(map[rune]int)
	for _, form := range group {
		for _, question := range form {
			answerCounts[question]++
		}
	}

	tot := 0
	for _, count := range answerCounts {
		if count == numberOfPeople {
			tot++
		}
	}
	return tot
}

func part1(forms [][]string) {
	tot := 0
	for _, group := range forms {
		tot += countUniqueYes(group)
	}

	fmt.Printf("Part 1: %v\n", tot)
}

func part2(forms [][]string) {
	tot := 0
	for _, group := range forms {
		tot += countQuestionsAllYes(group)
	}

	fmt.Printf("Part 2: %v\n", tot)
}

func Run() {
	forms, err := shared.ReadFileByBlankLine("days/day06/input.txt")
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	part1(forms)
	part2(forms)
}
