package shared

import (
	"bufio"
	"os"
	"strconv"
)

func ReadFileByLine(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		cerr := file.Close()
		if cerr != nil && err == nil {
			err = cerr
		}
	}(file)
	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func ReadFileByLineToInt(filename string) ([]int, error) {
	lines, err := ReadFileByLine(filename)
	if err != nil {
		return nil, err
	}

	var numbers []int
	for _, line := range lines {
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, number)
	}

	return numbers, nil
}

func ReadFileByBlankLine(filename string) ([][]string, error) {
	var groupedLines [][]string
	var currentGroup []string

	lines, err := ReadFileByLine(filename)
	if err != nil {
		return nil, err
	}

	for _, line := range lines {
		if line == "" {
			groupedLines = append(groupedLines, currentGroup)
			currentGroup = []string{}
			continue
		}

		currentGroup = append(currentGroup, line)
	}

	groupedLines = append(groupedLines, currentGroup)
	return groupedLines, nil
}

type Set[T comparable] struct {
	elements map[T]struct{}
}

func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{elements: make(map[T]struct{})}
	for _, item := range items {
		s.Add(item)
	}
	return s
}

func (s *Set[T]) Add(item T) {
	s.elements[item] = struct{}{}
}

func (s *Set[T]) Remove(item T) {
	delete(s.elements, item)
}

func (s *Set[T]) Contains(item T) bool {
	_, exists := s.elements[item]
	return exists
}

func (s *Set[T]) Size() int {
	return len(s.elements)
}

func (s *Set[T]) Items() []T {
	items := make([]T, 0, len(s.elements))
	for item := range s.elements {
		items = append(items, item)
	}
	return items
}
