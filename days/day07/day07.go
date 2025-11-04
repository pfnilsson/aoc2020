package day07

import (
	"aoc2020/shared"
	"errors"
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
)

const (
	shinyGold            = "shiny gold"
	containingBagPattern = `(?P<container_bag>[\w\s]+) bags contain (?P<contents>.*)`
	containedBagPattern  = `(?P<count>\d+) (?P<contained_bag>[\w\s]+) bag?s*`
)

func parseBags(lines []string) (map[string]map[string]int, error) {
	containingBagRegex, err := regexp.Compile(containingBagPattern)
	if err != nil {
		return nil, err
	}

	containedBagRegex, err := regexp.Compile(containedBagPattern)
	if err != nil {
		return nil, err
	}

	bags := make(map[string]map[string]int)
	for _, line := range lines {
		matches := containingBagRegex.FindStringSubmatch(line)

		if matches == nil {
			return nil, errors.New("no string match")
		}

		containerBag := matches[1]
		contents := matches[2]

		if contents == "no other bags." {
			continue
		}

		containedBags := strings.Split(contents, ", ")
		for _, bag := range containedBags {
			containedMatches := containedBagRegex.FindStringSubmatch(bag)

			if containedMatches == nil {
				return nil, errors.New("no match found")
			}

			count, err := strconv.Atoi(containedMatches[1])
			if err != nil {
				return nil, err
			}

			containedBag := containedMatches[2]
			if bags[containerBag] != nil {
				bags[containerBag][containedBag] = count
			} else {
				bags[containerBag] = map[string]int{containedBag: count}
			}

		}
	}

	return bags, nil
}

type luggageProcessor struct {
	bags         map[string]map[string]int
	containsGold map[string]bool
	contentCount map[string]int
}

func newLuggageProcessor(bags map[string]map[string]int) luggageProcessor {
	return luggageProcessor{bags: bags, containsGold: make(map[string]bool), contentCount: make(map[string]int)}
}

func (lp *luggageProcessor) containsShinyGold(bag string) bool {
	if contains, found := lp.containsGold[bag]; found {
		return contains
	}

	contents, found := lp.bags[bag]
	if !found {
		return false
	}

	for containedBag := range contents {
		if containedBag == shinyGold {
			lp.containsGold[bag] = true
			return true
		}

		if lp.containsGold[containedBag] = lp.containsShinyGold(containedBag); lp.containsGold[containedBag] {
			return true
		}

	}
	lp.containsGold[bag] = false
	return false
}

func (lp *luggageProcessor) countContained(bag string) int {
	if count, found := lp.contentCount[bag]; found {
		return count
	}

	totalBags := 0
	for innerBag, count := range lp.bags[bag] {
		totalBags += (lp.countContained(innerBag) + 1) * count
	}

	lp.contentCount[bag] = totalBags
	return totalBags
}

func part1(bags map[string]map[string]int) {
	count := 0
	lp := newLuggageProcessor(bags)

	for bag := range bags {
		if lp.containsShinyGold(bag) {
			count++
		}
	}
	fmt.Printf("Part 1: %v\n", count)
}

func part2(bags map[string]map[string]int) {
	lp := newLuggageProcessor(bags)
	containedBags := lp.countContained(shinyGold)

	fmt.Printf("Part 1: %v\n", containedBags)
}
func Run() {
	lines, err := shared.ReadFileByLine("days/day07/input.txt")
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	bags, err := parseBags(lines)
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	part1(bags)
	part2(bags)

}
