package day03

import (
	"aoc2020/shared"
	"fmt"
	"log"
)

type slope struct {
	XSlope int
	YSlope int
}

type treeMap struct {
	Trees [][]string
}

func newTreeMap(lines []string) treeMap {
	trees := make([][]string, len(lines))
	for y, line := range lines {
		trees[y] = make([]string, len(line))
		for x, char := range line {
			trees[y][x] = string(char)
		}
	}
	return treeMap{trees}
}

func (tm *treeMap) get(x, y int) (string, error) {
	if y < 0 || y >= len(tm.Trees) {
		return "", fmt.Errorf("y out of bounds")
	}

	return tm.Trees[y][x%len(tm.Trees[y])], nil
}

func part1(tm treeMap) {
	s := slope{XSlope: 3, YSlope: 1}
	trees, err := countTreesInPath(tm, s)
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	fmt.Printf("Part 1: %v\n", trees)
}

func part2(tm treeMap) {
	slopes := []slope{
		{XSlope: 1, YSlope: 1},
		{XSlope: 3, YSlope: 1},
		{XSlope: 5, YSlope: 1},
		{XSlope: 7, YSlope: 1},
		{XSlope: 1, YSlope: 2},
	}

	treeCountMul := 1
	for _, s := range slopes {
		treeCount, err := countTreesInPath(tm, s)
		if err != nil {
			log.Fatalf("Error: %v", err)
			return
		}

		treeCountMul *= treeCount
	}

	fmt.Printf("Part 2: %v\n", treeCountMul)
}

func countTreesInPath(tm treeMap, s slope) (int, error) {
	x, y := 0, 0
	trees := 0

	for y < len(tm.Trees) {
		val, err := tm.get(x, y)
		if err != nil {
			log.Fatalf("invalid state")
			return 0, err
		}

		if val == "#" {
			trees++
		}

		x = x + s.XSlope
		y = y + s.YSlope
	}

	return trees, nil
}

func Run() {
	lines, err := shared.ReadFileByLine("days/day03/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	tm := newTreeMap(lines)

	part1(tm)
	part2(tm)
}
