package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	buttons := readFile("day5.test.txt")

	visited := make(map[int]bool)
	visited[0] = true
	queue := []int{0}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, btn := range buttons {
			next := apply(current, btn)

			if !visited[next] {
				visited[next] = true
				queue = append(queue, next)
			}
		}
	}

	sum := 0
	for v := range visited {
		sum += v
	}

	fmt.Println("answer:", sum)
}

func apply(value int, ins string) int {
	firstChar := ins[0]

	if firstChar == '*' {
		multiplier, err := strconv.Atoi(ins[1:])
		if err != nil {
			panic(err)
		}
		result := value * multiplier

		if result > 9999 {
			return value
		}

		return result
	}

	if firstChar == '/' {
		divisor, err := strconv.Atoi(ins[1:])
		if err != nil {
			panic(err)
		}
		if divisor == 0 {
			panic("dividing by zero")
		}
		return value / divisor
	}

	if strings.Contains(ins, "->") {
		parts := strings.Split(ins, "->")
		a, b := parts[0], parts[1]
		valueStr := strconv.Itoa(value)
		newStr := strings.ReplaceAll(valueStr, a, b)
		result, err := strconv.Atoi(newStr)
		if err != nil {
			panic(err)
		}

		if result > 9999 {
			return value
		}

		return result
	}

	if ins == "oct" {

		result := oct(value)

		if result > 9999 {
			return value
		}

		return result
	}

	if ins == "bksp" {
		if value == 0 {
			return 0
		}
		valueStr := strconv.Itoa(value)
		if len(valueStr) == 1 {
			return 0
		}
		newStr := valueStr[:len(valueStr)-1]
		result, err := strconv.Atoi(newStr)
		if err != nil {
			panic(err)
		}

		return result
	}

	if value == 0 {
		num, err := strconv.Atoi(ins)
		if err != nil {
			panic(err)
		}
		return num
	}
	valueStr := strconv.Itoa(value)
	concat := valueStr + ins
	result, err := strconv.Atoi(concat)
	if err != nil {
		panic(err)
	}

	if result > 9999 {
		return value
	}

	return result
}

func oct(n int) int {
	s := strconv.FormatInt(int64(n), 8)
	v, _ := strconv.Atoi(s)
	return v
}

func readFile(filename string) []string {
	file, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	line := strings.TrimSpace(string(file))
	tokens := strings.Split(line, " ")

	var buttons []string
	for _, t := range tokens {
		if len(t) >= 2 && t[0] == '[' && t[len(t)-1] == ']' {
			buttons = append(buttons, t[1:len(t)-1])
		}
	}

	return buttons
}
