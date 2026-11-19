package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}

func (node *Node) Bcast(round int, val int, nodes []*Node) {
	for _, dest := range nodes {
		dest.inbox <- Message{
			SenderID: node.id,
			Round:    round,
			Value:    val,
		}
	}
}

func (node *Node) MaliciousBcastState(nodes []*Node) {
	for _, dest := range nodes {
		dest.inbox <- Message{
			SenderID: node.id,
			Round:    1,
			Value:    rand.Intn(2),
		}
	}
}

func (node *Node) MaliciousBcastTie(nodes []*Node) {
	for _, dest := range nodes {
		dest.inbox <- Message{
			SenderID: node.id,
			Round:    2,
			Value:    rand.Intn(2),
		}
	}
}

func Maj(votes []int, n int) (int, int) {
	count1 := 0
	for _, v := range votes {
		if v == 1 {
			count1++
		}
	}
	count0 := n - count1
	if count1 >= n/2+1 {
		return 1, count1
	}
	if count0 > count1 {
		return 0, count0
	}
	return 0, count0
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	firstLine := strings.Fields(scanner.Text())
	n, _ := strconv.Atoi(firstLine[0])
	s, _ := strconv.Atoi(firstLine[1])

	scanner.Scan()
	valFields := strings.Fields(scanner.Text())

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		val, _ := strconv.Atoi(valFields[i])
		nodes[i] = &Node{
			id:    i,
			x:     val,
			s:     s,
			n:     n,
			inbox: make(chan Message, 2*n),
		}
	}

	t := 0
	for {
		for i := 0; i < n; i++ {
			nodes[i].isByzantine = false
		}

		f := 0
		if s > 0 {
			f = rand.Intn(s + 1)
		}
		perm := rand.Perm(n)
		for i := 0; i < f; i++ {
			nodes[perm[i]].isByzantine = true
		}

		for i := 0; i < n; i++ {
			if nodes[i].isByzantine {
				nodes[i].MaliciousBcastState(nodes)
			} else {
				nodes[i].Bcast(1, nodes[i].x, nodes)
			}
		}

		majorities := make([]int, n)
		mults := make([]int, n)

		for i := 0; i < n; i++ {
			votes := make([]int, 0, n)
			for j := 0; j < n; j++ {
				msg := <-nodes[i].inbox
				votes = append(votes, msg.Value)
			}
			majorities[i], mults[i] = Maj(votes, n)
		}

		king := t % n
		if nodes[king].isByzantine {
			nodes[king].MaliciousBcastTie(nodes)
		} else {
			nodes[king].Bcast(2, majorities[king], nodes)
		}

		for i := 0; i < n; i++ {
			tieMsg := <-nodes[i].inbox
			tie := tieMsg.Value

			if !nodes[i].isByzantine {
				if float64(mults[i]) > float64(n)/2.0+float64(s) {
					nodes[i].x = majorities[i]
				} else {
					nodes[i].x = tie
				}
			}
		}

		if t > s+1 {
			break
		}
		t++
	}

	for i := 0; i < n; i++ {
		if !nodes[i].isByzantine {
			fmt.Println(nodes[i].x)
			break
		}
	}
}
