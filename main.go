package main

import (
	"aoc2020/days/day01"
	"aoc2020/days/day02"
	"aoc2020/days/day03"
	"aoc2020/days/day04"
	"aoc2020/days/day05"
	"aoc2020/days/day06"
	"aoc2020/days/day07"
	"aoc2020/days/day08"
	"aoc2020/days/day09"
	"flag"
	"fmt"
)

func main() {
	day := flag.Int("day", 0, "Specify day number to run (1-25)")
	flag.Parse()

	switch *day {
	case 1:
		day01.Run()
	case 2:
		day02.Run()
	case 3:
		day03.Run()
	case 4:
		day04.Run()
	case 5:
		day05.Run()
	case 6:
		day06.Run()
	case 7:
		day07.Run()
	case 8:
		day08.Run()
	case 9:
		day09.Run()
	default:
		fmt.Println("Please specify a valid day (1-25).")

	}
}
