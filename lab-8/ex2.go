package main

import "fmt"

type Message struct {
	Tip      string
	SenderID int
	Value    int
	Reply    chan int
}

type Node struct {
	id     int
	x      int
	n      int
	primar int
	inbox  chan Message
}

func (nod *Node) run(inboxuri []chan Message) {
	for msg := range nod.inbox {
		switch msg.Tip {
		case "R":
			msg.Reply <- nod.x
		case "W":
			if nod.id != nod.primar {
				transfer := make(chan int)
				inboxuri[nod.primar] <- Message{Tip: "TRANSFER", SenderID: nod.id, Reply: transfer}
				nod.x = <-transfer
				nod.primar = nod.id
				ack := make(chan int, nod.n)
				for j := 0; j < nod.n; j++ {
					if j != nod.id {
						inboxuri[j] <- Message{Tip: "PRIMAR", SenderID: nod.id, Reply: ack}
					}
				}
				for j := 1; j < nod.n; j++ {
					<-ack
				}
			}
			nod.x = msg.Value
			msg.Reply <- nod.x
		case "TRANSFER":
			nod.primar = msg.SenderID
			msg.Reply <- nod.x
		case "PRIMAR":
			nod.primar = msg.SenderID
			msg.Reply <- nod.id
		case "SYNC":
			if nod.id != nod.primar {
				inboxuri[nod.primar] <- msg
				continue
			}
			ack := make(chan int, nod.n)
			for j := 0; j < nod.n; j++ {
				if j != nod.id {
					inboxuri[j] <- Message{Tip: "UPDATE", SenderID: nod.id, Value: nod.x, Reply: ack}
				}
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
		noduri = append(noduri, Node{id: i, x: 0, n: n, primar: 0, inbox: inboxuri[i]})
	}
	for i := range noduri {
		go noduri[i].run(inboxuri)
	}

	for k := 0; k < m; k++ {
		var tip string
		var id, val int
		fmt.Scan(&tip)
		raspuns := make(chan int)
		switch tip {
		case "R":
			fmt.Scan(&id)
			inboxuri[id] <- Message{Tip: "R", SenderID: -1, Reply: raspuns}
			fmt.Println(<-raspuns)
		case "W":
			fmt.Scan(&id, &val)
			inboxuri[id] <- Message{Tip: "W", SenderID: -1, Value: val, Reply: raspuns}
			<-raspuns
		case "SYNC":
			inboxuri[0] <- Message{Tip: "SYNC", SenderID: -1, Reply: raspuns}
			<-raspuns
		}
	}
}
