package day02

import (
	"aoc2020/shared"
	"fmt"
	"log"
	"strings"
)

type policy struct {
	FirstPos  int
	SecondPos int
	Letter    string
	Password  string
}

func newPolicy(line string) policy {
	var first, second int
	var letter, password string

	_, err := fmt.Sscanf(line, "%d-%d %1s: %s", &first, &second, &letter, &password)
	if err != nil {
		log.Fatalf("Error: %v", err)
		return policy{}
	}

	return policy{
		FirstPos:  first,
		SecondPos: second,
		Letter:    letter,
		Password:  password,
	}
}

func (p *policy) validatePolicyRentalPlace() bool {
	occurences := strings.Count(p.Password, p.Letter)
	return occurences >= p.FirstPos && occurences <= p.SecondPos
}

func (p *policy) validatePolicyToboggan() bool {
	first := string(p.Password[p.FirstPos-1]) == p.Letter
	second := string(p.Password[p.SecondPos-1]) == p.Letter

	return first != second
}

func part1(lines []string) {
	validPasswords := 0
	for _, line := range lines {
		policy := newPolicy(line)

		if policy.validatePolicyRentalPlace() {
			validPasswords++
		}
	}

	fmt.Printf("Part 1: %v\n", validPasswords)
}

func part2(lines []string) {
	validPasswords := 0
	for _, line := range lines {
		p := newPolicy(line)

		if p.validatePolicyToboggan() {
			validPasswords++
		}
	}

	fmt.Printf("Part 1: %v\n", validPasswords)
}

func Run() {
	lines, err := shared.ReadFileByLine("days/day02/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	part1(lines)
	part2(lines)

}
