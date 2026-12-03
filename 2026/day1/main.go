package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func readFile() []int {
	file, err := os.Open("day1.test.txt")
	if err != nil {
		panic(err)
	}
	var nums []int

	scanner := bufio.NewScanner(file)
	defer file.Close()

	for scanner.Scan() {
		text := scanner.Text()
		text = strings.TrimSpace(text)
		num, err := strconv.Atoi(text)
		if err != nil {
			panic(err)
		}

		nums = append(nums, num)
	}

	if scanner.Err() != nil {
		fmt.Printf("error: %s\n", scanner.Err())
	}

	return nums

}

// PART 1
func part1() {
	lines := readFile()

	items := map[int]int{}

	for _, num := range lines {
		_, ok := items[num]

		if ok {
			items[num]++
		} else {
			items[num] = 1
		}
	}

	mostCommonEntries := top3Entries(items)

	total := 1

	for _, v := range mostCommonEntries {
		fmt.Println("hmm", v.key)
		total *= v.key
	}

	fmt.Println("Part 1 answer ", total)

}

type entry struct {
	key int
	val int
}

func top3Entries(m map[int]int) []entry {
	entries := make([]entry, 0, len(m))

	for k, v := range m {
		entries = append(entries, entry{key: k, val: v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return b.val - a.val
	})

	if len(entries) > 3 {
		return entries[:3]
	}

	return entries
}

// PART 2
func bottom3Entries(m map[int]int) []entry {
	entries := make([]entry, 0, len(m))

	for k, v := range m {
		entries = append(entries, entry{key: k, val: v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		return a.val - b.val
	})

	if len(entries) > 3 {
		return entries[:3]
	}

	return entries
}

func part2() {
	lines := readFile()

	items := map[int]int{}

	for _, num := range lines {
		_, ok := items[num]

		if ok {
			items[num]++
		} else {
			items[num] = 1
		}
	}

	leastCommonEntries := bottom3Entries(items)

	total := 1

	for _, v := range leastCommonEntries {
		fmt.Println("hmm", v.key)
		total *= v.key
	}

	fmt.Println("Part 2 answer ", total)

}

func main() {
	part1()
	part2()
}
