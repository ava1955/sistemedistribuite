package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
	Alive     bool
}

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0
	for src := 0; src < n; src++ {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]
			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}
	return diam
}

func main() {

	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	s, _ := strconv.Atoi(firstLine[1])

	scanner.Scan()
	tokenFields := strings.Fields(scanner.Text())
	nodes := make([]Node, n)

	for i := 0; i < n; i++ {
		val, _ := strconv.Atoi(tokenFields[i])
		mem := make(Memory)
		mem[Info{ID: i, Value: val}] = struct{}{}
		nodes[i] = Node{
			ID:    i,
			M:     mem,
			Alive: true,
		}
	}

	adj := make([][]int, n)
	for i := 0; i < n; i++ {
		scanner.Scan()
		neighborFields := strings.Fields(scanner.Text())
		for _, nf := range neighborFields {
			v, _ := strconv.Atoi(nf)
			adj[i] = append(adj[i], v)
		}
		nodes[i].Neighbors = adj[i]
	}

	d := diametru(adj)
	if d == -1 {
		fmt.Println("Graful nu este tare conex.")
		return
	}

	crashes := 0
	t := 0
	stopIter := 0

	for {
		if crashes < s && rand.Intn(2) == 1 {
			var aliveIDs []int
			for i := 0; i < n; i++ {
				if nodes[i].Alive {
					aliveIDs = append(aliveIDs, i)
				}
			}
			if len(aliveIDs) > 1 {
				victim := aliveIDs[rand.Intn(len(aliveIDs))]
				nodes[victim].Alive = false
				crashes++
			}
		}

		nextM := make([]Memory, n)
		for i := 0; i < n; i++ {
			nextM[i] = make(Memory)
			for k := range nodes[i].M {
				nextM[i][k] = struct{}{}
			}
		}

		for i := 0; i < n; i++ {
			if !nodes[i].Alive {
				continue
			}
			for _, neighbor := range nodes[i].Neighbors {
				if nodes[neighbor].Alive {
					for k := range nodes[i].M {
						nextM[neighbor][k] = struct{}{}
					}
				}
			}
		}

		for i := 0; i < n; i++ {
			if nodes[i].Alive {
				nodes[i].M = nextM[i]
			}
		}

		if t > (s+1)*d {
			stopIter = t
			break
		}
		t++
	}

	fmt.Println("Diametrul:", d)
	fmt.Println("Iteratia de oprire:", stopIter)

	for i := 0; i < n; i++ {
		if nodes[i].Alive {
			var result []Info
			for k := range nodes[i].M {
				result = append(result, k)
			}
			sort.Slice(result, func(a, b int) bool {
				return result[a].ID < result[b].ID
			})
			for idx, info := range result {
				if idx > 0 {
					fmt.Print(" ")
				}
				fmt.Printf("(%d, %d)", info.ID, info.Value)
			}
			fmt.Println()
			break
		}
	}
}
