package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type OpKind int

const (
	OpIns  OpKind = 0
	OpDel  OpKind = 1
	OpNoop OpKind = 2
)

type Operation struct {
	Kind OpKind
	Pos  int
	Char string
	ID   int
}

type CmdKind int

const (
	CmdLocalIns  CmdKind = 0
	CmdLocalDel  CmdKind = 1
	CmdLocalRead CmdKind = 2
	CmdSyncReq   CmdKind = 3
	CmdRemoteOp  CmdKind = 4
)

type ClientCommand struct {
	Kind CmdKind
	Pos  int
	Char string
	Op   Operation
	Resp chan string
}

func IT(o1, o2 Operation) Operation {
	if o1.Kind == OpNoop || o2.Kind == OpNoop {
		return o1
	}

	if o1.Kind == OpIns && o2.Kind == OpIns {
		if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ID < o1.ID) {
			o1.Pos++
		}
		return o1
	}

	if o1.Kind == OpIns && o2.Kind == OpDel {
		if o2.Pos < o1.Pos {
			o1.Pos--
		}
		return o1
	}

	if o1.Kind == OpDel && o2.Kind == OpIns {
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}
		return o1
	}

	if o1.Kind == OpDel && o2.Kind == OpDel {
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			o1.Kind = OpNoop
		}
		return o1
	}

	return o1
}

func applyOp(doc string, op Operation) string {
	if op.Kind == OpNoop {
		return doc
	}
	runes := []rune(doc)
	if op.Kind == OpIns {
		if op.Pos < 0 {
			op.Pos = 0
		}
		if op.Pos > len(runes) {
			op.Pos = len(runes)
		}
		r := []rune(op.Char)[0]
		res := make([]rune, 0, len(runes)+1)
		res = append(res, runes[:op.Pos]...)
		res = append(res, r)
		res = append(res, runes[op.Pos:]...)
		return string(res)
	}
	if op.Kind == OpDel {
		if op.Pos < 0 || op.Pos >= len(runes) {
			return doc
		}
		res := make([]rune, 0, len(runes)-1)
		res = append(res, runes[:op.Pos]...)
		res = append(res, runes[op.Pos+1:]...)
		return string(res)
	}
	return doc
}

func clientWorker(id int, n int, cmdChan chan ClientCommand, serverChan chan Operation, systemWG *sync.WaitGroup) {
	doc := ""
	var buffer []Operation

	for cmd := range cmdChan {
		switch cmd.Kind {
		case CmdLocalIns:
			op := Operation{Kind: OpIns, Pos: cmd.Pos, Char: cmd.Char, ID: id}
			doc = applyOp(doc, op)
			buffer = append(buffer, op)

		case CmdLocalDel:
			op := Operation{Kind: OpDel, Pos: cmd.Pos, Char: "", ID: id}
			doc = applyOp(doc, op)
			buffer = append(buffer, op)

		case CmdLocalRead:
			cmd.Resp <- doc

		case CmdSyncReq:
			if len(buffer) > 0 {
				systemWG.Add(len(buffer) * n)
				for _, op := range buffer {
					serverChan <- op
				}
				buffer = make([]Operation, 0)
			}
			cmd.Resp <- "done"

		case CmdRemoteOp:
			S := cmd.Op
			var newBuffer []Operation
			for _, L := range buffer {
				newBuffer = append(newBuffer, IT(L, S))
				S = IT(S, L)
			}
			buffer = newBuffer
			doc = applyOp(doc, S)
			systemWG.Done()
		}
	}
}

func serverWorker(serverChan chan Operation, clientChans []chan ClientCommand, systemWG *sync.WaitGroup) {
	serverDoc := ""

	for op := range serverChan {
		serverDoc = applyOp(serverDoc, op)
		for otherID, ch := range clientChans {
			if otherID != op.ID {
				ch <- ClientCommand{Kind: CmdRemoteOp, Op: op}
			}
		}
		systemWG.Done()
	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		return
	}
	line1 := strings.Fields(scanner.Text())
	if len(line1) < 2 {
		return
	}
	n, _ := strconv.Atoi(line1[0])
	m, _ := strconv.Atoi(line1[1])

	serverChan := make(chan Operation, 1000)
	clientChans := make([]chan ClientCommand, n)
	for i := 0; i < n; i++ {
		clientChans[i] = make(chan ClientCommand, 1000)
	}

	var systemWG sync.WaitGroup

	for i := 0; i < n; i++ {
		go clientWorker(i, n, clientChans[i], serverChan, &systemWG)
	}

	go serverWorker(serverChan, clientChans, &systemWG)

	for i := 0; i < m; i++ {
		if !scanner.Scan() {
			break
		}
		tokens := strings.Fields(scanner.Text())
		if len(tokens) == 0 {
			continue
		}

		cmd := tokens[0]
		switch cmd {
		case "INS":
			id, _ := strconv.Atoi(tokens[1])
			pos, _ := strconv.Atoi(tokens[2])
			char := tokens[3]
			clientChans[id] <- ClientCommand{Kind: CmdLocalIns, Pos: pos, Char: char}

		case "DEL":
			id, _ := strconv.Atoi(tokens[1])
			pos, _ := strconv.Atoi(tokens[2])
			clientChans[id] <- ClientCommand{Kind: CmdLocalDel, Pos: pos}

		case "READ":
			id, _ := strconv.Atoi(tokens[1])
			resp := make(chan string)
			clientChans[id] <- ClientCommand{Kind: CmdLocalRead, Resp: resp}
			docStr := <-resp
			fmt.Printf("\"%s\"\n", docStr)

		case "SYNC":
			for id := 0; id < n; id++ {
				resp := make(chan string)
				clientChans[id] <- ClientCommand{Kind: CmdSyncReq, Resp: resp}
				<-resp
				systemWG.Wait()
			}
		}
	}
}
