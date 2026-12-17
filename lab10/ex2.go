package main

import (
	"fmt"
	"math/rand"
	"sync"
)

const eps = 1e-4

type Message struct {
	val float64
}

type Nod struct {
	id  int
	val float64
}

type Muchie struct {
	x, y int
}

func (n *Nod) run(canale [][]chan Message, vecin int, wg *sync.WaitGroup) {
	defer wg.Done()
	canale[n.id][vecin] <- Message{val: n.val}
	msg := <-canale[vecin][n.id]
	n.val = (n.val + msg.val) / 2
}

func consens(noduri []Nod) bool {
	val_min, val_max := noduri[0].val, noduri[0].val
	for _, nod := range noduri {
		val_min = min(val_min, nod.val)
		val_max = max(val_max, nod.val)
	}
	return val_max-val_min <= eps
}

func main() {
	var n, m, k int

	fmt.Scan(&n, &m, &k)

	noduri := []Nod{}
	for i := 0; i < n; i++ {
		var val float64
		fmt.Scan(&val)
		noduri = append(noduri, Nod{id: i, val: val})
	}

	canale := make([][]chan Message, n)
	for i := 0; i < n; i++ {
		canale[i] = make([]chan Message, n)
	}

	muchii := []Muchie{}
	for i := 0; i < m; i++ {
		var x, y int
		fmt.Scan(&x, &y)
		canale[x][y] = make(chan Message, 1)
		canale[y][x] = make(chan Message, 1)
		muchii = append(muchii, Muchie{x: x, y: y})
	}

	for t := 0; t < k && m > 0; t++ {
		ales := muchii[rand.Intn(len(muchii))]
		var wg sync.WaitGroup
		wg.Add(2)
		go noduri[ales.x].run(canale, ales.y, &wg)
		go noduri[ales.y].run(canale, ales.x, &wg)
		wg.Wait()
	}

	if consens(noduri) {
		fmt.Printf("Consens: %.4f\n", noduri[0].val)
		return
	}
	for i, nod := range noduri {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Printf("%.4f", nod.val)
	}
	fmt.Println()
}
