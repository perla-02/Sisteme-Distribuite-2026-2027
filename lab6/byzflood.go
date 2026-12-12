package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"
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

// Functie pentru calcularea majoritatii
func majority(values []int) int {
	count0, count1 := 0, 0

	for _, v := range values {
		if v == 0 {
			count0++
		} else {
			count1++
		}
	}

	if count1 > count0 {
		return 1
	}

	return 0
}

// Runda 1: Broadcast stare
func broadcastState(nodes []Node, round int) [][]Message {
	messages := make([][]Message, len(nodes))

	for i := range nodes {
		for j := range nodes {
			if i == j {
				continue
			}

			value := nodes[i].x

			if nodes[i].isByzantine {
				// Nodul bizantin trimite valori diferite
				// sau aleatorii destinatarilor
				value = rand.Intn(2)
			}

			messages[j] = append(messages[j], Message{
				SenderID: i,
				Round:    round,
				Value:    value,
			})
		}
	}

	return messages
}

// Runda 2: Broadcast Tie
func broadcastTie(nodes []Node, t int, majorityValue int) [][]Message {
	messages := make([][]Message, len(nodes))

	// Liderul fazei este nodul t
	for j := range nodes {
		if j == t {
			continue
		}

		value := majorityValue

		if nodes[t].isByzantine {
			// Liderul bizantin trimite valori contradictorii
			value = rand.Intn(2)
		}

		messages[j] = append(messages[j], Message{
			SenderID: t,
			Round:    2,
			Value:    value,
		})
	}

	return messages
}

func main() {
	rand.Seed(time.Now().UnixNano())

	reader := bufio.NewReader(os.Stdin)

	var n, s int
	fmt.Fscan(reader, &n, &s)

	if n <= 0 || s < 0 || n <= 4*s {
		fmt.Println("Input invalid: trebuie sa fie n > 4*s")
		return
	}

	nodes := make([]Node, n)

	for i := 0; i < n; i++ {
		var value int
		fmt.Fscan(reader, &value)

		if value != 0 && value != 1 {
			fmt.Println("Stare initiala invalida")
			return
		}

		nodes[i] = Node{
			id:          i,
			x:           value,
			s:           s,
			n:           n,
			isByzantine: false,
			inbox:       make(chan Message, n*2),
		}
	}

	// Alegem primele s noduri ca fiind bizantine.
	// Pentru testare, pot fi schimbate aceste noduri.
	for i := 0; i < s; i++ {
		nodes[i].isByzantine = true
	}

	// Executam algoritmul ByzFlood
	for t := 0; t < n; t++ {

		// RUNDA 1: fiecare nod transmite starea curenta
		messages := broadcastState(nodes, 1)

		// Fiecare nod colecteaza mesajele
		for i := 0; i < n; i++ {
			nodes[i].inbox = make(chan Message, n*2)

			for _, msg := range messages[i] {
				nodes[i].inbox <- msg
			}
		}

		// Calculam majoritatea pentru fiecare nod
		majorities := make([]int, n)

		for i := 0; i < n; i++ {
			values := []int{nodes[i].x}

			for len(nodes[i].inbox) > 0 {
				msg := <-nodes[i].inbox
				values = append(values, msg.Value)
			}

			majorities[i] = majority(values)
		}

		// RUNDA 2: liderul t transmite valoarea Tie
		tieMessages := broadcastTie(nodes, t, majorities[t])

		tieValues := make([]int, n)
		tieValues[t] = majorities[t]

		for i := 0; i < n; i++ {
			if i == t {
				continue
			}

			for _, msg := range tieMessages[i] {
				tieValues[i] = msg.Value
			}
		}

		// Actualizarea starilor nodurilor
		for i := 0; i < n; i++ {
			if nodes[i].isByzantine {
				continue
			}

			nodes[i].x = tieValues[i]
		}
	}

	// Calculam consensul final al nodurilor corecte
	result := -1

	for i := 0; i < n; i++ {
		if nodes[i].isByzantine {
			continue
		}

		if result == -1 {
			result = nodes[i].x
		} else if result != nodes[i].x {
			fmt.Println("Eroare: nu s-a obtinut consensul")
			return
		}
	}

	fmt.Println(result)
}
