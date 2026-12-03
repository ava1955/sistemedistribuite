package main

import (
	"fmt"
)

type Message struct {
	Type   string
	Val    int
	NewPri int
	Reply  chan int
}

func node(id int, n int, channels []chan Message) {
	x := 0
	primaryID := 0

	for msg := range channels[id] {
		switch msg.Type {
		case "R1":
			msg.Reply <- x
		case "W1":
			if primaryID != id {
				transferCh := make(chan int)
				channels[primaryID] <- Message{Type: "TRANSFER", NewPri: id, Reply: transferCh}
				x = <-transferCh

				ackCh := make(chan int, n-1)
				for i := 0; i < n; i++ {
					if i != id {
						channels[i] <- Message{Type: "SET_PRIMARY", NewPri: id, Reply: ackCh}
					}
				}
				for i := 0; i < n-1; i++ {
					<-ackCh
				}
				primaryID = id
			}
			x = msg.Val
			msg.Reply <- 1
		case "TRANSFER":
			msg.Reply <- x
		case "SET_PRIMARY":
			primaryID = msg.NewPri
			msg.Reply <- 1
		case "SYNC_CMD":
			ackCh := make(chan int, n-1)
			for i := 0; i < n; i++ {
				if i != id {
					channels[i] <- Message{Type: "W4", Val: x, Reply: ackCh}
				}
			}
			for i := 0; i < n-1; i++ {
				<-ackCh
			}
			msg.Reply <- 1
		case "W4":
			x = msg.Val
			msg.Reply <- 1
		}
	}
}

func main() {
	var n, m int
	if _, err := fmt.Scan(&n, &m); err != nil {
		return
	}

	channels := make([]chan Message, n)
	for i := 0; i < n; i++ {
		channels[i] = make(chan Message, 10)
		go node(i, n, channels)
	}

	currentPrimary := 0

	for i := 0; i < m; i++ {
		var op string
		fmt.Scan(&op)
		if op == "R" {
			var id int
			fmt.Scan(&id)
			reply := make(chan int)
			channels[id] <- Message{Type: "R1", Reply: reply}
			fmt.Println(<-reply)
		} else if op == "W" {
			var id, val int
			fmt.Scan(&id, &val)
			reply := make(chan int)
			channels[id] <- Message{Type: "W1", Val: val, Reply: reply}
			<-reply
			currentPrimary = id
		} else if op == "SYNC" {
			reply := make(chan int)
			channels[currentPrimary] <- Message{Type: "SYNC_CMD", Reply: reply}
			<-reply
		}
	}

	for i := 0; i < n; i++ {
		close(channels[i])
	}
}
