package day08

import (
	"aoc2020/shared"
	"fmt"
	"log"
	"strconv"
	"strings"
)

const (
	nop                      = "nop"
	acc                      = "acc"
	jmp                      = "jmp"
	statusInfiniteLoop       = "loop"
	statusTerminates         = "terminate"
	statusInvalidInstruction = "invalid instruction"
	statusOutOfBounds        = "out of bounds"
)

type instruction struct {
	operation string
	value     int
}

func newInstruction(instructionLine string) (instruction, error) {
	splitInst := strings.Split(instructionLine, " ")
	op := splitInst[0]
	val, err := strconv.Atoi(splitInst[1])
	if err != nil {
		return instruction{}, err
	}
	return instruction{operation: op, value: val}, nil
}

type programState struct {
	accumulator int
	pointer     int
	seen        shared.Set[int]
	status      string
}

func newProgramState() programState {
	return programState{seen: *shared.NewSet[int]()}
}

func runInstructions(instructions []instruction) programState {
	state := newProgramState()

	for !state.seen.Contains(state.pointer) {
		if state.pointer < 0 || state.pointer > len(instructions) {
			state.status = statusOutOfBounds
			return state
		}

		if state.pointer == len(instructions) {
			state.status = statusTerminates
			return state
		}

		inst := instructions[state.pointer]

		state.seen.Add(state.pointer)

		switch inst.operation {
		case nop:
			state.pointer++
		case acc:
			state.accumulator += inst.value
			state.pointer++
		case jmp:
			state.pointer += inst.value
		default:
			state.status = statusInvalidInstruction
			return state
		}
	}

	state.status = statusInfiniteLoop
	return state
}

func part1(instructions []instruction) {
	state := runInstructions(instructions)

	fmt.Printf("Part 1: %v\n", state.accumulator)
}

func part2(instructions []instruction) {
	for i, inst := range instructions {
		testCase := make([]instruction, len(instructions))
		copy(testCase, instructions)

		switch inst.operation {
		case nop:
			testCase[i].operation = jmp
		case jmp:
			testCase[i].operation = nop
		default:
			continue
		}

		state := runInstructions(testCase)

		if state.status == statusTerminates {
			fmt.Printf("Part 2: %v\n", state.accumulator)
			return
		}
	}
}

func Run() {
	instructionsRaw, err := shared.ReadFileByLine("days/day08/input.txt")
	if err != nil {
		log.Fatalf("Error: %v\n", err)
	}

	var instructions []instruction
	for _, instructionRaw := range instructionsRaw {
		inst, err := newInstruction(instructionRaw)
		if err != nil {
			log.Fatalf("Error: %v\n", err)
		}

		instructions = append(instructions, inst)
	}

	part1(instructions)
	part2(instructions)
}
