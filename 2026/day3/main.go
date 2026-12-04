package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// number of times that four trees occur exactly at the four corners of a grid-aligned square
// 35 #
// 46 .

func main() {
	input := readFile()

	for _, line := range input {
		fmt.Println(line)
	}

}

func readFile() [][]byte {
	file, err := os.Open("day3.test.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	scanner := bufio.NewScanner(file)

	var lines [][]byte

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		lines = append(lines, []byte(line))
	}

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return lines

}
