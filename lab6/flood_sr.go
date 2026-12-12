package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
	Alive     bool
}

// Memoria iniciala a unui nod
func newMemory(id, value int) Memory {
	m := make(Memory)
	m[Info{ID: id, Value: value}] = struct{}{}
	return m
}

// Reuniunea a doua memorii
func merge(dest Memory, src Memory) {
	for info := range src {
		dest[info] = struct{}{}
	}
}

// Copierea memoriei
func copyMemory(src Memory) Memory {
	dst := make(Memory)
	merge(dst, src)
	return dst
}

// Calcularea diametrului folosind BFS
func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0

	for src := 0; src < n; src++ {
		dist := make([]int, n)

		for i := range dist {
			dist[i] = -1
		}

		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]

			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}

			if d > diam {
				diam = d
			}
		}
	}

	return diam
}

// Verifica daca graful este tare conex
func isStronglyConnected(adj [][]int) bool {
	return diametru(adj) != -1
}

// Citeste o linie cu numere intregi
func parseLine(line string) ([]int, error) {
	fields := strings.Fields(line)
	result := make([]int, 0)

	for _, field := range fields {
		v, err := strconv.Atoi(field)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}

	return result, nil
}

// Algoritmul FloodSet s-robust
func floodSet(nodes []Node, s, diameter int) (int, int) {
	n := len(nodes)

	// Numarul maxim de iteratii
	maxIterations := (s + 1) * diameter

	crashed := 0
	iteration := 0

	for iteration < maxIterations {
		iteration++

		// Memoriile primite in aceasta runda
		received := make([]Memory, n)

		for i := 0; i < n; i++ {
			received[i] = make(Memory)
		}

		// Runda sincrona: toate nodurile active trimit
		// o copie a memoriei lor catre vecini
		for i := 0; i < n; i++ {
			if !nodes[i].Alive {
				continue
			}

			for _, neighbor := range nodes[i].Neighbors {
				merge(received[neighbor], nodes[i].M)
			}
		}

		// Actualizarea memoriei dupa primirea mesajelor
		for i := 0; i < n; i++ {
			if nodes[i].Alive {
				merge(nodes[i].M, received[i])
			}
		}

		// Simulam aleator un crash dupa transmiterea mesajelor
		if crashed < s && rand.Intn(2) == 0 {
			var candidates []int

			for i := 0; i < n; i++ {
				if nodes[i].Alive {
					candidates = append(candidates, i)
				}
			}

			if len(candidates) > 1 {
				victim := candidates[rand.Intn(len(candidates))]
				nodes[victim].Alive = false
				crashed++

				fmt.Fprintf(os.Stderr,
					"Iteratia %d: nodul %d a intrat in crash\n",
					iteration, victim)
			}
		}
	}

	return iteration, crashed
}

func main() {
	rand.Seed(time.Now().UnixNano())

	scanner := bufio.NewScanner(os.Stdin)

	// Linia 1: n si s
	if !scanner.Scan() {
		return
	}

	firstLine, err := parseLine(scanner.Text())
	if err != nil || len(firstLine) != 2 {
		fmt.Println("Input invalid")
		return
	}

	n, s := firstLine[0], firstLine[1]

	if n <= 0 || s < 0 || s >= n {
		fmt.Println("Valori n si s invalide")
		return
	}

	// Linia 2: valorile initiale
	if !scanner.Scan() {
		fmt.Println("Lipsesc token-urile")
		return
	}

	values, err := parseLine(scanner.Text())

	if err != nil || len(values) != n {
		fmt.Println("Numar invalid de token-uri")
		return
	}

	nodes := make([]Node, n)
	adj := make([][]int, n)

	// Initializarea nodurilor
	for i := 0; i < n; i++ {
		nodes[i] = Node{
			ID:    i,
			M:     newMemory(i, values[i]),
			Alive: true,
		}
	}

	// Citirea listelor de adiacenta
	for i := 0; i < n; i++ {
		if !scanner.Scan() {
			fmt.Println("Lipsesc liste de adiacenta")
			return
		}

		neighbors, err := parseLine(scanner.Text())
		if err != nil {
			fmt.Println("Lista de adiacenta invalida")
			return
		}

		for _, v := range neighbors {
			if v < 0 || v >= n || v == i {
				fmt.Println("Vecin invalid")
				return
			}

			adj[i] = append(adj[i], v)
		}

		nodes[i].Neighbors = adj[i]
	}

	// Verificarea conexiunii tari
	diameter := diametru(adj)

	if diameter == -1 {
		fmt.Println("Graful nu este tare conex")
		return
	}

	fmt.Println("Diametrul grafului:", diameter)

	// Executarea algoritmului
	iteration, crashed := floodSet(nodes, s, diameter)

	fmt.Println("Iteratia de oprire:", iteration)
	fmt.Println("Numar noduri crash:", crashed)

	// Alegem un nod corect
	resultNode := -1

	for i := 0; i < n; i++ {
		if nodes[i].Alive {
			resultNode = i
			break
		}
	}

	if resultNode == -1 {
		fmt.Println("Nu exista noduri corecte")
		return
	}

	// Sortarea memoriei dupa ID
	var result []Info

	for info := range nodes[resultNode].M {
		result = append(result, info)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	fmt.Println("Memoria finala a nodului corect:")

	for _, info := range result {
		fmt.Printf("(%d, %d) ", info.ID, info.Value)
	}

	fmt.Println()
}
