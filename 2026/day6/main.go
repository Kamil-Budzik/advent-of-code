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

	smallestValue := 10000
	centerKey := -1

	for v := range graph {
		ecc := graph.findEccentricity(v)
		if ecc < smallestValue {
			smallestValue = ecc
			centerKey = v
		}
	}

	fmt.Println("cen:", centerKey, "ecc:", smallestValue)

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

// GRAPH LOGIC
type Graph map[int][]int

func (g Graph) addEdge(a, b int) {
	// Adding both ways, so a -> b and b -> a
	g[a] = append(g[a], b)
	g[b] = append(g[b], a)
}

func (g Graph) findEccentricity(v int) int {
	ecc := 0
	for _, d := range g.bfs(v) {
		if d > ecc {
			ecc = d
		}
	}
	return ecc
}

func (g Graph) bfs(start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]

		for _, w := range g[v] {
			if _, seen := dist[w]; seen {
				continue
			}
			dist[w] = dist[v] + 1
			queue = append(queue, w)
		}
	}
	return dist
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
