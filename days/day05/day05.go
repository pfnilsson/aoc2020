package day05

import (
	"aoc2020/shared"
	"errors"
	"fmt"
	"log"
	"slices"
)

const (
	lowerCharRow     = 'F'
	lowerCharCol     = 'L'
	upperCharRow     = 'B'
	upperCharCol     = 'R'
	maxRow           = 127
	maxCol           = 7
	rowColSplitIndex = 7
	rowMultiplier    = 8
)

type boardingPass struct {
	rowCode string
	colCode string
}

func newBoardingPass(code string) boardingPass {
	return boardingPass{rowCode: code[:rowColSplitIndex], colCode: code[rowColSplitIndex:]}
}

func (bp *boardingPass) row() (int, error) {
	return findPosition(bp.rowCode, lowerCharRow, upperCharRow, maxRow)
}

func (bp *boardingPass) col() (int, error) {
	return findPosition(bp.colCode, lowerCharCol, upperCharCol, maxCol)
}

func (bp *boardingPass) seatID() (int, error) {
	row, err := bp.row()
	if err != nil {
		return 0, err
	}

	col, err := bp.col()
	if err != nil {
		return 0, err
	}

	return row*rowMultiplier + col, nil
}

func findPosition(code string, lowerChar, upperChar rune, max int) (int, error) {
	lower, upper := 0, max
	var mid int

	for _, char := range code {
		mid = (upper + lower) / 2

		switch char {
		case lowerChar:
			upper = mid
		case upperChar:
			lower = mid + 1
		default:
			return 0, errors.New("invalid boarding pass")
		}
	}

	if lower != upper {
		return 0, errors.New("incompatible state")
	}

	return lower, nil
}

func getSeatIDs(boardingPasses []string) ([]int, error) {
	var seatIDs []int

	for _, bp := range boardingPasses {
		b := newBoardingPass(bp)
		seatID, err := b.seatID()
		if err != nil {
			return nil, err
		}

		seatIDs = append(seatIDs, seatID)
	}
	return seatIDs, nil
}

func part1(seatIDs []int) {
	fmt.Printf("Part 1: %v\n", slices.Max(seatIDs))
}

func part2(seatIds []int) {
	minID, maxID := slices.Min(seatIds), slices.Max(seatIds)
	seatSet := shared.NewSet(seatIds...)

	for i := minID; i <= maxID; i++ {
		if !seatSet.Contains(i) {
			fmt.Printf("Part 2: %v\n", i)
			break
		}
	}
}

func Run() {
	boardingPasses, err := shared.ReadFileByLine("days/day05/input.txt")
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	seatIDs, err := getSeatIDs(boardingPasses)
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	part1(seatIDs)
	part2(seatIDs)
}
