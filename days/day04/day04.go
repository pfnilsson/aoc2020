package day04

import (
	"aoc2020/shared"
	"fmt"
	"log"
	"strconv"
	"strings"
	"unicode"
)

var validColors = map[string]struct{}{
	"amb": {},
	"blu": {},
	"brn": {},
	"gry": {},
	"grn": {},
	"hzl": {},
	"oth": {}}

type passport struct {
	birthYear      string
	issueYear      string
	expirationYear string
	height         string
	hairColor      string
	eyeColor       string
	passportID     string
}

func (p *passport) hasAllFields() bool {
	return p.birthYear != "" &&
		p.issueYear != "" &&
		p.expirationYear != "" &&
		p.height != "" &&
		p.hairColor != "" &&
		p.eyeColor != "" &&
		p.passportID != ""
}

func (p *passport) hasValidBirthYear() bool {
	birthYear, err := strconv.Atoi(p.birthYear)
	return err == nil && birthYear <= 2002 && birthYear >= 1920
}

func (p *passport) hasValidIssueYear() bool {
	issueYear, err := strconv.Atoi(p.issueYear)
	return err == nil && issueYear <= 2020 && issueYear >= 2010
}

func (p *passport) hasValidExpirationYear() bool {
	expirationYear, err := strconv.Atoi(p.expirationYear)
	return err == nil && expirationYear <= 2030 && expirationYear >= 2020
}

func (p *passport) hasValidHeight() bool {
	cutoff := len(p.height) - 2
	value, unit := p.height[:cutoff], p.height[cutoff:]
	height, err := strconv.Atoi(value)
	if err != nil {
		return false
	}

	if unit == "cm" {
		return height >= 150 && height <= 193
	}
	if unit == "in" {
		return height >= 59 && height <= 76
	}

	return false
}

func (p *passport) hasValidHairColor() bool {
	if rune(p.hairColor[0]) != '#' {
		return false
	}

	if len(p.hairColor) != 7 {
		return false
	}

	for _, char := range p.hairColor[1:] {
		if !unicode.IsLetter(char) && !unicode.IsNumber(char) {
			return false
		}
	}
	return true
}

func (p *passport) hasValidEyeColor() bool {
	_, found := validColors[p.eyeColor]
	return found
}

func (p *passport) hasValidPassportID() bool {
	if len(p.passportID) != 9 {
		return false
	}

	for _, char := range p.passportID {
		if !unicode.IsNumber(char) {
			return false
		}
	}
	return true
}

func (p *passport) isValid() bool {
	return p.hasValidBirthYear() &&
		p.hasValidIssueYear() &&
		p.hasValidExpirationYear() &&
		p.hasValidHeight() &&
		p.hasValidHairColor() &&
		p.hasValidEyeColor() &&
		p.hasValidPassportID()
}

type passportBuilder struct {
	passport passport
}

func newPassportBuilder() *passportBuilder {
	return &passportBuilder{}
}

func (pb *passportBuilder) setBirthYear(year string) *passportBuilder {
	pb.passport.birthYear = year
	return pb
}

func (pb *passportBuilder) setIssueYear(year string) *passportBuilder {
	pb.passport.issueYear = year
	return pb
}

func (pb *passportBuilder) setExpirationYear(year string) *passportBuilder {
	pb.passport.expirationYear = year
	return pb
}

func (pb *passportBuilder) setHeight(height string) *passportBuilder {
	pb.passport.height = height
	return pb
}

func (pb *passportBuilder) setHairColor(color string) *passportBuilder {
	pb.passport.hairColor = color
	return pb
}

func (pb *passportBuilder) setEyeColor(color string) *passportBuilder {
	pb.passport.eyeColor = color
	return pb
}

func (pb *passportBuilder) setPassportID(id string) *passportBuilder {
	pb.passport.passportID = id
	return pb
}

func (pb *passportBuilder) build() passport {
	return pb.passport
}

func (pb *passportBuilder) reset() *passportBuilder {
	pb.passport = passport{}
	return pb
}

var methodMap = map[string]func(*passportBuilder, interface{}) *passportBuilder{
	"byr": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setBirthYear(val.(string)) },
	"iyr": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setIssueYear(val.(string)) },
	"eyr": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setExpirationYear(val.(string)) },
	"hgt": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setHeight(val.(string)) },
	"hcl": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setHairColor(val.(string)) },
	"ecl": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setEyeColor(val.(string)) },
	"pid": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb.setPassportID(val.(string)) },
	"cid": func(pb *passportBuilder, val interface{}) *passportBuilder { return pb },
}

func passportsFromLines(lines []string) []passport {
	var passports []passport
	ppBuilder := newPassportBuilder()

	for _, line := range lines {
		if line == "" {
			pp := ppBuilder.build()
			passports = append(passports, pp)
			ppBuilder.reset()
			continue
		}

		keyValuePairs := strings.Split(line, " ")
		for _, keyValuePair := range keyValuePairs {
			keyValue := strings.Split(keyValuePair, ":")
			key, value := keyValue[0], keyValue[1]
			methodMap[key](ppBuilder, value)
		}
	}

	pp := ppBuilder.build()
	passports = append(passports, pp)
	return passports
}

func part1(passports []passport) {
	validPassports := 0
	for _, pp := range passports {
		if pp.hasAllFields() {
			validPassports++
		}
	}
	fmt.Printf("Part 1: %d\n", validPassports)
}

func part2(passports []passport) {
	validPassports := 0
	for _, pp := range passports {
		if pp.hasAllFields() && pp.isValid() {
			validPassports++
		}
	}
	fmt.Printf("Part 2: %d\n", validPassports)
}

func Run() {
	lines, err := shared.ReadFileByLine("days/day04/input.txt")
	if err != nil {
		log.Fatalf("Error: %v", err)
		return
	}

	passports := passportsFromLines(lines)

	part1(passports)
	part2(passports)
}
