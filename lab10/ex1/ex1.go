package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	From int
}

type Nod struct {
	ID        int
	State     string
	Neighbors []int
	InChan    chan Message
}

type RundaSync struct {
	startSend chan struct{}
	startRecv chan struct{}
}

func main() {
	var n, m, s int
	if _, err := fmt.Scan(&n, &m, &s); err != nil {
		return
	}

	adj := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		adj[u] = append(adj[u], v)
		adj[v] = append(adj[v], u)
	}

	noduri := make([]*Nod, n)
	for i := 0; i < n; i++ {
		state := "S"
		if i == s {
			state = "I"
		}
		noduri[i] = &Nod{
			ID:        i,
			State:     state,
			Neighbors: adj[i],
			InChan:    make(chan Message, n),
		}
	}

	rundaChan := make(chan RundaSync)
	sentChan := make(chan int, n)
	infectedChan := make(chan bool, n)
	quitChan := make(chan struct{})

	for i := 0; i < n; i++ {
		go func(node *Nod) {
			for {
				select {
				case <-quitChan:
					return
				case sync := <-rundaChan:
					<-sync.startSend
					sent := 0
					if node.State == "I" && len(node.Neighbors) > 0 {
						neighborID := node.Neighbors[rand.Intn(len(node.Neighbors))]
						noduri[neighborID].InChan <- Message{From: node.ID}
						sent = 1
					}
					sentChan <- sent
					<-sync.startRecv
					primit := false
					for len(node.InChan) > 0 {
						<-node.InChan
						primit = true
					}
					if node.State == "S" && primit {
						node.State = "I"
					}
					infectedChan <- (node.State == "I")
				}
			}
		}(noduri[i])
	}

	totalRunde := 0
	totalMesaje := 0
	infectate := 1

	for infectate < n {
		totalRunde++
		sync := RundaSync{
			startSend: make(chan struct{}),
			startRecv: make(chan struct{}),
		}
		for i := 0; i < n; i++ {
			rundaChan <- sync
		}

		close(sync.startSend)
		for i := 0; i < n; i++ {
			totalMesaje += <-sentChan
		}

		close(sync.startRecv)
		infectate = 0
		for i := 0; i < n; i++ {
			if <-infectedChan {
				infectate++
			}
		}
	}

	close(quitChan)

	fmt.Println(totalRunde)
	fmt.Println(totalMesaje)
}
