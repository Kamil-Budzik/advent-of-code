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

	fmt.Println("curr", positionOfCurrent)
	fmt.Println("wp", string(waypointsPattern))
	fmt.Println("next", positionOfNext)

	return positionOfNext
}

func main() {
	input := readFile()

	fmt.Println(calculateTheDistanceToNextColor('b', 'o'))

	// PART 1
	// current := byte('r')
	// totalDistance := 0
	// for _, val := range input {
	// 	totalDistance += calculateTheDistanceToNextColor(current, val)
	// 	current = val
	// }
	//
	// fmt.Println("Part 1: ", totalDistance)

	// PART 2
	current := byte('r')
	appearances := countAppearances(input)

	totalDistance := 0
	for range input {
		greatestDistance := 0
		var greatestDistanceKey byte

		for key, v := range appearances {
			if v == 0 {
				continue
			}

			currDistance := calculateTheDistanceToNextColor(current, key)
			if currDistance > greatestDistance {
				greatestDistance = currDistance
				greatestDistanceKey = key
			}
		}

		appearances[greatestDistanceKey]--
		totalDistance += greatestDistance
		current = greatestDistanceKey
	}

	fmt.Println("Part 2 answer ", totalDistance)

}

func countAppearances(input []byte) map[byte]int {
	appearances := make(map[byte]int)
	for _, v := range input {
		appearances[v]++
	}
	return appearances
}
