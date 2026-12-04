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

type Grid = [][]byte

var grid Grid

func main() {
	grid = readFile()
	totalSquares := 0

	// PART 1
	// for x, line := range grid {
	// 	for y, r1 := range line {
	// 		if r1 == '#' {
	// 			for size := 1; size < 150; size++ {
	// 				if isOutOfBounds(x, y, size) {
	// 					break
	// 				}
	// 				r2 := grid[x][y+size]
	// 				r3 := grid[x+size][y]
	// 				r4 := grid[x+size][y+size]
	//
	// 				if r1 == r2 && r1 == r3 && r1 == r4 {
	// 					fmt.Println("WE HAVE A SQUARE BRO")
	// 					totalSquares++
	// 				}
	//
	// 			}
	//
	// 		}
	// 	}
	// }
	//
	// fmt.Println("Part 1: ", totalSquares)

	// PART 2
	var allHashesLocation [][]int

	for x, line := range grid {
		for y, c := range line {
			if c == '#' {
				allHashesLocation = append(allHashesLocation, []int{x, y})
			}
		}
	}

	for i := 0; i < len(allHashesLocation); i++ {
		for j := i + 1; j < len(allHashesLocation); j++ {
			curr := allHashesLocation[i]
			next := allHashesLocation[j]

			r1, c1 := curr[0], curr[1]
			r2, c2 := next[0], next[1]

			a := r2 - r1
			b := c2 - c1

			// First Vector = (-b, a)
			r3, c3 := r2-b, c2+a
			r4, c4 := r1-b, c1+a

			if isHash(r3, c3) && isHash(r4, c4) {
				totalSquares++
			}

			// Second Vector (b, -a)
			r3, c3 = r2+b, c2-a
			r4, c4 = r1+b, c1-a

			if isHash(r3, c3) && isHash(r4, c4) {
				totalSquares++
			}
		}
	}

	totalSquares /= 4

	fmt.Println("Part 2: ", totalSquares)

}

func isHash(r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[0]) && grid[r][c] == '#'
}

func isOutOfBounds(x, y, size int) bool {
	return (x+size) >= len(grid) || (y+size) >= len(grid[0])
}

func readFile() Grid {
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
