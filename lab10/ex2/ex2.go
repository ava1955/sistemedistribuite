package main

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
)

type GossipMessage struct {
	FromID int
	Value  float64
	Reply  chan float64
}

type Nod struct {
	ID        int
	Value     float64
	Neighbors []int
	InChan    chan GossipMessage
}

type Edge struct {
	u, v int
}

func main() {
	var n, m, k int
	if _, err := fmt.Scan(&n, &m, &k); err != nil {
		return
	}

	values := make([]float64, n)
	for i := 0; i < n; i++ {
		fmt.Scan(&values[i])
	}

	edges := make([]Edge, m)
	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		edges[i] = Edge{u: u, v: v}
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	noduri := make([]*Nod, n)
	channels := make([]chan GossipMessage, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan GossipMessage, 1)
		noduri[i] = &Nod{
			ID:        i,
			Value:     values[i],
			Neighbors: adj[i],
			InChan:    channels[i],
		}
	}

	startStepChan := make([]chan int, n)
	for i := 0; i < n; i++ {
		startStepChan[i] = make(chan int, 1)
	}

	stepDone := make(chan bool, 1)
	quit := make(chan bool)

	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func(node *Nod) {
			defer wg.Done()

			for {
				select {
				case targetID := <-startStepChan[node.ID]:
					replyChan := make(chan float64, 1)
					channels[targetID] <- GossipMessage{
						FromID: node.ID,
						Value:  node.Value,
						Reply:  replyChan,
					}

					partnerValue := <-replyChan
					node.Value = (node.Value + partnerValue) / 2.0
					stepDone <- true

				case msg := <-node.InChan:
					oldValue := node.Value
					node.Value = (node.Value + msg.Value) / 2.0
					msg.Reply <- oldValue

				case <-quit:
					return
				}
			}
		}(noduri[i])
	}

	if m > 0 {
		for t := 0; t < k; t++ {
			edge := edges[rand.Intn(m)]
			initiator, target := edge.u, edge.v
			if rand.Intn(2) == 1 {
				initiator, target = edge.v, edge.u
			}

			startStepChan[initiator] <- target
			<-stepDone
		}
	}

	close(quit)
	wg.Wait()

	minVal, maxVal := noduri[0].Value, noduri[0].Value
	sum := 0.0
	for i := 0; i < n; i++ {
		if noduri[i].Value < minVal {
			minVal = noduri[i].Value
		}
		if noduri[i].Value > maxVal {
			maxVal = noduri[i].Value
		}
		sum += noduri[i].Value
	}

	if math.Abs(maxVal-minVal) < 1e-4 {
		fmt.Printf("Consens: %.4f\n", sum/float64(n))
	} else {
		for i := 0; i < n; i++ {
			fmt.Printf("%.4f", noduri[i].Value)
			if i < n-1 {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
