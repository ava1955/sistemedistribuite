package main

import (
	"fmt"
)

type Message struct {
	Type  string
	Val   int
	Reply chan int
}

func node(id int, n int, channels []chan Message) {
	x := 0
	for msg := range channels[id] {
		switch msg.Type {
		case "R1":
			msg.Reply <- x
		case "W1":
			if id == 0 {
				x = msg.Val
				ackCh := make(chan int, n-1)
				for i := 1; i < n; i++ {
					channels[i] <- Message{Type: "W3", Val: x, Reply: ackCh}
				}
				for i := 1; i < n; i++ {
					<-ackCh
				}
				msg.Reply <- 1
			} else {
				go func(val int, reply chan int) {
					fwdReply := make(chan int)
					channels[0] <- Message{Type: "W2", Val: val, Reply: fwdReply}
					<-fwdReply
					reply <- 1
				}(msg.Val, msg.Reply)
			}
		case "W2":
			x = msg.Val
			ackCh := make(chan int, n-1)
			for i := 1; i < n; i++ {
				channels[i] <- Message{Type: "W3", Val: x, Reply: ackCh}
			}
			for i := 1; i < n; i++ {
				<-ackCh
			}
			msg.Reply <- 1
		case "W3":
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
		}
	}

	for i := 0; i < n; i++ {
		close(channels[i])
	}
}
