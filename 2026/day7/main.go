package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	ins := readFile()

	p := resolve("SHOVEL", ins)
	fmt.Println("Answer ", p)
}

var cache = map[string][2]int{}

func resolve(name string, instructions map[string]Instruction) [2]int {
	if p, ok := cache[name]; ok {
		return p
	}
	ins := instructions[name]
	var p [2]int
	switch ins.kind {
	case "at":
		p = [2]int{ins.atA, ins.atB}
	case "from":
		base := resolve(ins.fromPoint, instructions)
		p = [2]int{base[0] + ins.fromValueX, base[1] + ins.fromValueY}
	case "between":
		a := resolve(ins.betweenA, instructions)
		b := resolve(ins.betweenB, instructions)
		p = [2]int{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}
	}
	cache[name] = p
	return p
}

func readFile() map[string]Instruction {
	file, err := os.Open("day7.test.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	instructions := make(map[string]Instruction)

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())

		parts := strings.SplitN(text, " is ", 2)
		name := strings.TrimSpace(parts[0])
		rest := parts[1]

		// KIND AT
		if trimmed, ok := strings.CutPrefix(rest, "at "); ok {
			splitted := strings.Split(trimmed, ",")
			a, err := strconv.Atoi(strings.TrimSpace(splitted[0]))
			if err != nil {
				panic(err)
			}
			b, err := strconv.Atoi(strings.TrimSpace(splitted[1]))
			if err != nil {
				panic(err)
			}
			instructions[name] = Instruction{kind: "at", atA: a, atB: b}
			continue
		}

		// KIND BETWEEN
		if trimmed, ok := strings.CutPrefix(rest, "between "); ok {
			splitted := strings.Split(trimmed, " and ")
			instructions[name] = Instruction{
				kind:     "between",
				betweenA: strings.TrimSpace(splitted[0]),
				betweenB: strings.TrimSpace(splitted[1]),
			}
			continue
		}

		// KIND FROM
		if strings.Contains(rest, " from ") {
			splitted := strings.Split(rest, " from ")
			fromPoint := strings.TrimSpace(splitted[1])

			xy := strings.Split(splitted[0], ",")
			x, err := strconv.Atoi(strings.TrimSpace(xy[0]))
			if err != nil {
				panic(err)
			}
			y, err := strconv.Atoi(strings.TrimSpace(xy[1]))
			if err != nil {
				panic(err)
			}
			instructions[name] = Instruction{
				kind:       "from",
				fromValueX: x,
				fromValueY: y,
				fromPoint:  fromPoint,
			}
			continue
		}
	}
	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return instructions
}

type Instruction struct {
	kind string // "at", "between", "from"

	atA int
	atB int

	betweenA string
	betweenB string

	fromPoint  string
	fromValueX int
	fromValueY int
}
