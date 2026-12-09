package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Mesaj yapısı
type Message struct {
	Sender int
	Ack    chan struct{}
}

// Node yapısı
type Node struct {
	ID        int
	Neighbors []int
	Infected  bool
	Channel   chan Message
}

func main() {
	var n, m, s int

	// Input oku
	fmt.Scan(&n, &m, &s)

	nodes := make([]Node, n)

	// Node'lari olustur
	for i := 0; i < n; i++ {
		nodes[i] = Node{
			ID:       i,
			Infected: false,
			Channel:  make(chan Message),
		}
	}

	// Graph olustur (undirected)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)

		nodes[u].Neighbors = append(nodes[u].Neighbors, v)
		nodes[v].Neighbors = append(nodes[v].Neighbors, u)
	}

	// Baslangicta sadece s enfekte
	nodes[s].Infected = true

	var wg sync.WaitGroup

	// Her node icin bir goroutine
	for i := 0; i < n; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			for msg := range nodes[id].Channel {
				// Mesajin alindigini bildir
				msg.Ack <- struct{}{}
			}
		}(i)
	}

	// Rastgele sayi uretici
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))

	rounds := 0
	totalMessages := 0

	// SI Push algoritmasi
	for {
		// Herkes enfekte mi?
		allInfected := true

		for i := 0; i < n; i++ {
			if !nodes[i].Infected {
				allInfected = false
				break
			}
		}

		if allInfected {
			break
		}

		rounds++

		// Round basindaki enfeksiyon durumunu kaydet
		wasInfected := make([]bool, n)

		for i := 0; i < n; i++ {
			wasInfected[i] = nodes[i].Infected
		}

		// Bu round'da yeni enfekte olanlar
		newlyInfected := make([]bool, n)

		// Her enfekte node bir komsu secer
		for i := 0; i < n; i++ {
			if wasInfected[i] {

				neighbors := nodes[i].Neighbors

				if len(neighbors) == 0 {
					continue
				}

				// Rastgele komsu sec
				j := neighbors[rng.Intn(len(neighbors))]

				// Push mesaji gonder
				ack := make(chan struct{})

				nodes[j].Channel <- Message{
					Sender: i,
					Ack:    ack,
				}

				// Mesajin alinmasini bekle
				<-ack

				totalMessages++

				// Yeni enfeksiyonu kaydet
				newlyInfected[j] = true
			}
		}

		// Round sonunda enfeksiyonlari uygula
		for i := 0; i < n; i++ {
			if newlyInfected[i] {
				nodes[i].Infected = true
			}
		}
	}

	// Goroutine'leri bitir
	for i := 0; i < n; i++ {
		close(nodes[i].Channel)
	}

	wg.Wait()

	// Output
	fmt.Println(rounds)
	fmt.Println(totalMessages)
}
