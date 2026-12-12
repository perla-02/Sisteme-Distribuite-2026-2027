package main

import (
	"bufio"
	"fmt"
	"os"
)

type Message struct {
	Type    string
	Value   int
	Primary int
	Reply   chan Message
}

// Fiecare nod isi mentine propria replica
func node(ch chan Message) {
	x := 0
	primary := 0

	for msg := range ch {
		switch msg.Type {

		case "READ":
			msg.Reply <- Message{Value: x}

		case "GET":
			msg.Reply <- Message{Value: x}

		case "SET":
			x = msg.Value
			msg.Reply <- Message{Type: "ACK"}

		case "ROLE":
			primary = msg.Primary
			msg.Reply <- Message{Type: "ACK"}
		}

		_ = primary
	}
}

// Trimite un mesaj si asteapta raspunsul
func send(ch chan Message, msg Message) Message {
	reply := make(chan Message)
	msg.Reply = reply

	ch <- msg
	return <-reply
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var n, m int
	fmt.Fscan(reader, &n, &m)

	if n <= 0 || m < 0 {
		fmt.Println("Input invalid")
		return
	}

	// Canale pentru toate nodurile
	channels := make([]chan Message, n)

	for i := 0; i < n; i++ {
		channels[i] = make(chan Message)
		go node(channels[i])
	}

	// Initial nodul 0 este replica principala
	primary := 0

	for i := 0; i < m; i++ {
		var op string
		fmt.Fscan(reader, &op)

		switch op {

		case "R":
			var id int
			fmt.Fscan(reader, &id)

			if id < 0 || id >= n {
				fmt.Println("ID invalid")
				return
			}

			// R1, R2: citire din replica locala
			result := send(channels[id], Message{
				Type: "READ",
			})

			fmt.Println(result.Value)

		case "W":
			var id, val int
			fmt.Fscan(reader, &id, &val)

			if id < 0 || id >= n {
				fmt.Println("ID invalid")
				return
			}

			// W2: transferul obiectului si al rolului
			if id != primary {

				// Vechiul principal trimite valoarea curenta
				result := send(channels[primary], Message{
					Type: "GET",
				})

				// Noul principal primeste obiectul x
				send(channels[id], Message{
					Type:  "SET",
					Value: result.Value,
				})

				// Actualizarea identitatii principalului
				primary = id

				for j := 0; j < n; j++ {
					send(channels[j], Message{
						Type:    "ROLE",
						Primary: primary,
					})
				}
			}

			// W3: scriere locala pe principal
			send(channels[primary], Message{
				Type:  "SET",
				Value: val,
			})

			// Nu actualizam backup-urile aici

		case "SYNC":

			// W4: principalul obtine valoarea curenta
			result := send(channels[primary], Message{
				Type: "GET",
			})

			// W5: sincronizarea tuturor replicilor
			for j := 0; j < n; j++ {
				send(channels[j], Message{
					Type:  "SET",
					Value: result.Value,
				})
			}

		default:
			fmt.Println("Operatie invalida")
			return
		}
	}

	// Inchiderea canalelor
	for i := 0; i < n; i++ {
		close(channels[i])
	}
}
