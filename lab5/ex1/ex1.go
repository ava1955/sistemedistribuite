package main

import (
	"fmt"
	"math"
	"os"
	"sync"
)

type Point struct {
	X, Y float64
}

func distance(p1 Point, p2 Point) float64 {
	return math.Sqrt((p1.X-p2.X)*(p1.X-p2.X) + (p1.Y-p2.Y)*(p1.Y-p2.Y))
}

func look(robots []Point, idx int, radius float64) []Point {
	var neighbors []Point
	for i, p := range robots {
		if i != idx && distance(robots[idx], p) < radius {
			neighbors = append(neighbors, p)
		}
	}
	return neighbors
}

func compute(pos Point, neighbors []Point) Point {
	sumX, sumY := pos.X, pos.Y
	for _, n := range neighbors {
		sumX += n.X
		sumY += n.Y
	}
	count := float64(1 + len(neighbors))
	return Point{
		X: sumX / count,
		Y: sumY / count,
	}
}

func move(robots []Point, newPositions []Point) {
	copy(robots, newPositions)
}

func compressRobots(robots []Point, eps float64) []Point {
	var active []Point
	for _, p := range robots {
		exists := false
		for _, a := range active {
			if distance(p, a) < eps {
				exists = true
				break
			}
		}
		if !exists {
			active = append(active, p)
		}
	}
	return active
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("eroare", err)
		return
	}
	defer file.Close()

	var n int
	fmt.Fscan(file, &n)

	if n > 50 {
		n = 50
	}

	robots := make([]Point, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(file, &robots[i].X, &robots[i].Y)
	}

	radius := 16.0
	epsilon := 1e-4
	maxIterations := 50

	for iter := 1; iter <= maxIterations; iter++ {
		robots = compressRobots(robots, epsilon)
		if len(robots) <= 1 {
			fmt.Printf("Rendezvous atins la iteratia %d in punctul (%.4f, %.4f)\n", iter-1, robots[0].X, robots[0].Y)
			break
		}

		newPositions := make([]Point, len(robots))
		var wg sync.WaitGroup

		for i := range robots {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				neighbors := look(robots, idx, radius)
				newPositions[idx] = compute(robots[idx], neighbors)
			}(i)
		}

		wg.Wait()
		move(robots, newPositions)

		fmt.Printf("Iteratia %d: %v\n", iter, robots)
	}
}
