package main

import (
	"fmt"
	"math/rand"
	"sync"
)

type Message struct {
	val bool
}

type Nod struct {
	id          int
	is_infected bool
}

func (n *Nod) run(canale [][]chan Message, wg *sync.WaitGroup) {
	defer wg.Done()
	if n.is_infected {
		vecini := []int{}
		for j, c := range canale[n.id] {
			if c != nil {
				vecini = append(vecini, j)
			}
		}
		ales := vecini[rand.Intn(len(vecini))]
		canal := canale[n.id][ales]

		//send infect
		select {
		case canal <- Message{val: true}:
		default:
		}
	} else {

		vecini := []int{}
		for j, c := range canale[n.id] {
			if c != nil {
				vecini = append(vecini, j)
			}
		}
		for _, v := range vecini {
			select {
			case msg := <-canale[v][n.id]:
				if msg.val {
					n.is_infected = msg.val
				}
			default:
			}
		}

	}
}

func converged(noduri []Nod) bool {
	for _, nod := range noduri {
		if !nod.is_infected {
			return false
		}
	}
	return true
}

func main() {
	var n, m, s int

	fmt.Scan(&n, &m, &s)

	canale := make([][]chan Message, n)
	for i := 0; i < n; i++ {
		canale[i] = make([]chan Message, n)
	}

	for i := 0; i < m; i++ {
		var x, y int
		fmt.Scan(&x, &y)
		canale[x][y] = make(chan Message, 1)
		canale[y][x] = make(chan Message, 1)
	}

	noduri := []Nod{}
	for i := 0; i < n; i++ {
		is_infected := i == s
		noduri = append(noduri, Nod{id: i, is_infected: is_infected})
	}

	for !converged(noduri) {
		var wg sync.WaitGroup
		for i := range noduri {
			wg.Add(1)
			go noduri[i].run(canale, &wg)
		}
		wg.Wait()
	}
	for _, n := range noduri {
		fmt.Print(n.is_infected, " ")
	}
}
