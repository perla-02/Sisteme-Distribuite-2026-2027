package main

import (
	"bufio"
	"fmt"
	"os"
)

type Message struct {
	Type  string
	Value int
	Reply chan Message
}

// Nodurile backup isi gestioneaza replica locala
func backupNode(ch chan Message) {
	x := 0

	for msg := range ch {
		switch msg.Type {
		case "READ":
			msg.Reply <- Message{Value: x}

		case "UPDATE":
			x = msg.Value
			msg.Reply <- Message{Type: "ACK"}
		}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var n, m int
	fmt.Fscan(reader, &n, &m)

	if n <= 0 || m < 0 {
		fmt.Println("Input invalid")
		return
	}

	// Nodul 0 este principal
	primary := 0
	primaryX := 0

	// Canale pentru nodurile backup
	channels := make([]chan Message, n)

	for i := 1; i < n; i++ {
		channels[i] = make(chan Message)
		go backupNode(channels[i])
	}

	for i := 0; i < m; i++ {
		var op string
		var id int

		fmt.Fscan(reader, &op, &id)

		if id < 0 || id >= n {
			fmt.Println("ID invalid")
			return
		}

		reply := make(chan Message)

		switch op {
		case "R":
			// Citire din replica locala
			if id == primary {
				fmt.Println(primaryX)
			} else {
				channels[id] <- Message{
					Type:  "READ",
					Reply: reply,
				}

				result := <-reply
				fmt.Println(result.Value)
			}

		case "W":
			var val int
			fmt.Fscan(reader, &val)

			// W2: redirectare catre nodul principal
			_ = id
			_ = primary

			// W3: actualizarea replicii principale
			primaryX = val

			// W4: actualizarea tuturor backup-urilor
			// si asteptarea ACK-urilor
			for j := 1; j < n; j++ {
				channels[j] <- Message{
					Type:  "UPDATE",
					Value: val,
					Reply: reply,
				}

				// W5: asteptam confirmarea
				<-reply
			}

		default:
			fmt.Println("Operatie invalida")
			return
		}
	}

	// Inchiderea canalelor
	for i := 1; i < n; i++ {
		close(channels[i])
	}
}
