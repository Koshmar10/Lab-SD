package main

import "fmt"

type Message struct {
	Tip      string
	SenderID int
	Value    int
	Reply    chan int
}

type Node struct {
	id    int
	x     int
	n     int
	inbox chan Message
}

func (nod *Node) run(inboxuri []chan Message) {
	for msg := range nod.inbox {
		switch msg.Tip {
		case "R":
			msg.Reply <- nod.x
		case "W":
			if nod.id != 0 {
				go func(msg Message) {
					confirmare := make(chan int)
					inboxuri[0] <- Message{Tip: "W", SenderID: nod.id, Value: msg.Value, Reply: confirmare}
					msg.Reply <- <-confirmare
				}(msg)
				continue
			}
			nod.x = msg.Value
			ack := make(chan int, nod.n)
			for j := 1; j < nod.n; j++ {
				inboxuri[j] <- Message{Tip: "UPDATE", SenderID: nod.id, Value: nod.x, Reply: ack}
			}
			for j := 1; j < nod.n; j++ {
				<-ack
			}
			msg.Reply <- nod.x
		case "UPDATE":
			nod.x = msg.Value
			msg.Reply <- nod.id
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	inboxuri := []chan Message{}
	noduri := []Node{}
	for i := 0; i < n; i++ {
		inboxuri = append(inboxuri, make(chan Message, n))
		noduri = append(noduri, Node{id: i, x: 0, n: n, inbox: inboxuri[i]})
	}
	for i := range noduri {
		go noduri[i].run(inboxuri)
	}

	for k := 0; k < m; k++ {
		var tip string
		var id, val int
		fmt.Scan(&tip, &id)
		raspuns := make(chan int)
		if tip == "R" {
			inboxuri[id] <- Message{Tip: "R", SenderID: -1, Reply: raspuns}
			fmt.Println(<-raspuns)
		} else {
			fmt.Scan(&val)
			inboxuri[id] <- Message{Tip: "W", SenderID: -1, Value: val, Reply: raspuns}
			<-raspuns
		}
	}
}
