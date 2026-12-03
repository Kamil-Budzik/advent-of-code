package main

import (
	"bytes"
	"fmt"
	"os"
)

func readFile() []byte {
	b, err := os.ReadFile("day2.txt")
	if err != nil {
		panic(err)
	}

	return bytes.TrimSpace(b)
}

func calculateTheDistanceToNextColor(curr, nextWaypoint byte) int {
	var waypointsPattern = "roygbvroygbvroygbvroygbvroygbv" // ...

	// if curr and next are the same then we need to go through the whole pattern which lenght is 6
	if curr == nextWaypoint {
		return 6
	}

	positionOfCurrent := bytes.IndexByte([]byte(waypointsPattern), curr)
	waypointsPattern = waypointsPattern[positionOfCurrent:]
	positionOfNext := bytes.IndexByte([]byte(waypointsPattern), nextWaypoint)

	// fmt.Println("curr", positionOfCurrent)
	// fmt.Println("wp", string(waypointsPattern))
	// fmt.Println("next", positionOfNext)

	return positionOfNext
}

func main() {
	input := readFile()

	fmt.Println(calculateTheDistanceToNextColor('b', 'o'))

	current := byte('r')
	totalDistance := 0
	for _, val := range input {
		totalDistance += calculateTheDistanceToNextColor(current, val)
		current = val
	}

	fmt.Println("Part 1: ", totalDistance)

}
