package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	graph := readFile()

	graph.print()
}

type Graph map[int][]int

func (g Graph) addEdge(a, b int) {
	// Adding both ways, so a -> b and b -> a
	g[a] = append(g[a], b)
	g[b] = append(g[b], a)
}

// Debug helper
func (g Graph) print() {
	keys := make([]int, 0, len(g))
	for k := range g {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	for _, k := range keys {
		fmt.Printf("%d: %v\n", k, g[k])
	}
}

func readFile() Graph {
	file, err := os.Open("day6.test.txt")
	if err != nil {
		panic(err)
	}

	scanner := bufio.NewScanner(file)
	defer file.Close()

	graph := make(Graph)

	for scanner.Scan() {
		text := strings.TrimSpace(scanner.Text())

		parts := strings.SplitN(text, "-", 2)
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}

		for _, s := range strings.Split(parts[1], ",") {
			neighbor, err := strconv.Atoi(s)
			if err != nil {
				panic(err)
			}
			graph.addEdge(id, neighbor)
		}
	}

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	return graph

}
