package main

import (
	"fmt"
	"slices"
)

type Command struct {
	Tip  string
	ID   int
	Pos  int
	Char rune
}

type Message struct {
	Tip   string
	Op    Command
	From  int
	Reply chan string
}

type Server struct {
	copy   string
	socket chan Message
}

type Client struct {
	id             int
	local_copy     string
	command_buffer []Command
	socket         chan Message
}

func apply(doc string, op Command) string {
	tmp := []rune(doc)
	switch op.Tip {
	case "INS":
		tmp = slices.Insert(tmp, op.Pos, op.Char)
	case "DEL":
		tmp = slices.Delete(tmp, op.Pos, op.Pos+1)
	}
	return string(tmp)
}

func IT(a Command, b Command) Command {
	if a.Tip == "NOOP" || b.Tip == "NOOP" {
		return a
	}
	if a.Tip == "INS" && b.Tip == "INS" {
		if b.Pos < a.Pos || (b.Pos == a.Pos && b.ID < a.ID) {
			a.Pos++
		}
	} else if a.Tip == "INS" && b.Tip == "DEL" {
		if b.Pos < a.Pos {
			a.Pos--
		}
	} else if a.Tip == "DEL" && b.Tip == "INS" {
		if b.Pos <= a.Pos {
			a.Pos++
		}
	} else if a.Tip == "DEL" && b.Tip == "DEL" {
		if b.Pos < a.Pos {
			a.Pos--
		} else if b.Pos == a.Pos {
			a.Tip = "NOOP"
		}
	}
	return a
}

func (c *Client) receive(s Command) {
	new_buffer := []Command{}
	for _, l := range c.command_buffer {
		new_buffer = append(new_buffer, IT(l, s))
		s = IT(s, l)
	}
	c.command_buffer = new_buffer
	c.local_copy = apply(c.local_copy, s)
}

func (c *Client) run(server chan Message) {
	for msg := range c.socket {
		switch msg.Tip {
		case "LOCAL":
			c.local_copy = apply(c.local_copy, msg.Op)
			c.command_buffer = append(c.command_buffer, msg.Op)
			msg.Reply <- ""
		case "READ":
			msg.Reply <- c.local_copy
		case "REMOTE":
			c.receive(msg.Op)
			msg.Reply <- ""
		case "SYNC":
			for _, op := range c.command_buffer {
				ack := make(chan string)
				server <- Message{Tip: "OP", Op: op, From: c.id, Reply: ack}
				<-ack
			}
			c.command_buffer = []Command{}
			msg.Reply <- ""
		}
	}
}

func (s *Server) run(socket_clienti []chan Message) {
	for msg := range s.socket {
		s.copy = apply(s.copy, msg.Op)
		ack := make(chan string, len(socket_clienti))
		for j := range socket_clienti {
			if j != msg.From {
				socket_clienti[j] <- Message{Tip: "REMOTE", Op: msg.Op, From: msg.From, Reply: ack}
			}
		}
		for j := 1; j < len(socket_clienti); j++ {
			<-ack
		}
		msg.Reply <- ""
	}
}

func main() {
	starting_copy := ""
	var n, m int

	fmt.Scan(&n, &m)

	sv := Server{copy: starting_copy, socket: make(chan Message)}
	clients := []Client{}
	socket_clienti := []chan Message{}

	for i := 0; i < n; i++ {
		socket_clienti = append(socket_clienti, make(chan Message))
		clients = append(clients, Client{id: i, local_copy: starting_copy, socket: socket_clienti[i]})
	}

	go sv.run(socket_clienti)
	for i := range clients {
		go clients[i].run(sv.socket)
	}

	for i := 0; i < m; i++ {
		//citire
		var cmd Command
		fmt.Scan(&cmd.Tip)
		switch cmd.Tip {
		case "INS":
			var c string
			fmt.Scan(&cmd.ID, &cmd.Pos, &c)
			cmd.Char = []rune(c)[0]
		case "DEL":
			fmt.Scan(&cmd.ID, &cmd.Pos)
		case "READ":
			fmt.Scan(&cmd.ID)
		}

		//executie comanda
		raspuns := make(chan string)
		switch cmd.Tip {
		case "INS", "DEL":
			socket_clienti[cmd.ID] <- Message{Tip: "LOCAL", Op: cmd, From: -1, Reply: raspuns}
			<-raspuns
		case "READ":
			socket_clienti[cmd.ID] <- Message{Tip: "READ", From: -1, Reply: raspuns}
			fmt.Printf("\"%s\"\n", <-raspuns)
		case "SYNC":
			for id := 0; id < n; id++ {
				socket_clienti[id] <- Message{Tip: "SYNC", From: -1, Reply: raspuns}
				<-raspuns
			}
		}
	}
}
