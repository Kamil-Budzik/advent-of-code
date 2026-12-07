package main

import (
	"fmt"
	"strings"
)

func getFewestPossibleInscrutions(line string) int {
	for i := 1; i <= len(line); i++ {
		curr := line[:i]
		repeatedLine := strings.Repeat(curr, len(line)/i+1)

		if repeatedLine[:len(line)] == line {
			return i
		}
	}

	return 0

}

var colors = "roygbv"

func main() {
	line := "?rv"

	for _, c := range line {
	curr:
		""
	}

	fmt.Println(getFewestPossibleInscrutions(line))

}

// func readFile()  {
// 	file, err := os.Open("day3.test.txt")
// 	if err != nil {
// 		panic(err)
// 	}
//
// 	defer file.Close()
//
// 	scanner := bufio.NewScanner(file)
//
// 	var lines [][]byte
//
// 	for scanner.Scan() {
// 		line := scanner.Text()
// 		line = strings.TrimSpace(line)
//
// 		lines = append(lines, []byte(line))
// 	}
//
// 	if scanner.Err() != nil {
// 		panic(scanner.Err())
// 	}
//
// 	return lines
//
// }
