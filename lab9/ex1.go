package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Operation types
const (
	INS  = "INS"
	DEL  = "DEL"
	NOOP = "NOOP"
)

// An operation made by a client
type Operation struct {
	Type string
	Pos  int
	Char rune
	ID   int
}

// Message sent from server to clients
type Message struct {
	Op  Operation
	Ack chan struct{}
}

// Message sent from client to server
type ServerRequest struct {
	Op   Operation
	From int
	Ack  chan struct{}
}

// Command sent to a client
type Command struct {
	Type string
	Pos  int
	Char rune
	Resp chan string
}

// Insert a character into a document
func insert(doc []rune, pos int, ch rune) []rune {
	doc = append(doc, 0)
	copy(doc[pos+1:], doc[pos:])
	doc[pos] = ch
	return doc
}

// Delete a character from a document
func deleteChar(doc []rune, pos int) []rune {
	return append(doc[:pos], doc[pos+1:]...)
}

// Apply an operation to a document
func apply(doc []rune, op Operation) []rune {
	switch op.Type {
	case INS:
		return insert(doc, op.Pos, op.Char)
	case DEL:
		return deleteChar(doc, op.Pos)
	}
	return doc
}

// Inclusion Transformation
func IT(o1, o2 Operation) Operation {
	if o1.Type == NOOP || o2.Type == NOOP {
		return o1
	}

	// INS vs INS
	if o1.Type == INS && o2.Type == INS {
		if o2.Pos < o1.Pos ||
			(o2.Pos == o1.Pos && o2.ID < o1.ID) {
			o1.Pos++
		}
	}

	// INS vs DEL
	if o1.Type == INS && o2.Type == DEL {
		if o2.Pos < o1.Pos {
			o1.Pos--
		}
	}

	// DEL vs INS
	if o1.Type == DEL && o2.Type == INS {
		if o2.Pos <= o1.Pos {
			o1.Pos++
		}
	}

	// DEL vs DEL
	if o1.Type == DEL && o2.Type == DEL {
		if o2.Pos < o1.Pos {
			o1.Pos--
		} else if o2.Pos == o1.Pos {
			o1.Type = NOOP
		}
	}

	return o1
}

// Client data
type Client struct {
	ID       int
	Document []rune
	Buffer   []Operation
	Commands chan Command
	Incoming chan Message
}

// Client goroutine
func clientRoutine(c *Client, server chan ServerRequest) {
	for {
		select {

		case cmd := <-c.Commands:

			switch cmd.Type {

			case INS:
				op := Operation{
					Type: INS,
					Pos:  cmd.Pos,
					Char: cmd.Char,
					ID:   c.ID,
				}

				c.Document = apply(c.Document, op)
				c.Buffer = append(c.Buffer, op)
				cmd.Resp <- ""

			case DEL:
				op := Operation{
					Type: DEL,
					Pos:  cmd.Pos,
					ID:   c.ID,
				}

				c.Document = apply(c.Document, op)
				c.Buffer = append(c.Buffer, op)
				cmd.Resp <- ""

			case "READ":
				cmd.Resp <- string(c.Document)

			case "SYNC":

				for _, op := range c.Buffer {
					ack := make(chan struct{})

					server <- ServerRequest{
						Op:   op,
						From: c.ID,
						Ack:  ack,
					}

					<-ack
				}

				c.Buffer = nil
				cmd.Resp <- ""
			}

		case msg := <-c.Incoming:

			s := msg.Op
			newBuffer := make([]Operation, 0)

			for _, localOp := range c.Buffer {

				newBuffer = append(
					newBuffer,
					IT(localOp, s),
				)

				s = IT(s, localOp)
			}

			c.Buffer = newBuffer
			c.Document = apply(c.Document, s)

			msg.Ack <- struct{}{}
		}
	}
}

// Server goroutine
func serverRoutine(
	n int,
	clients []*Client,
	server chan ServerRequest,
) {
	var document []rune

	for req := range server {

		// Apply operation to server document
		document = apply(document, req.Op)

		// Send operation to all other clients
		for i := 0; i < n; i++ {

			if i == req.From {
				continue
			}

			ack := make(chan struct{})

			clients[i].Incoming <- Message{
				Op:  req.Op,
				Ack: ack,
			}

			<-ack
		}

		req.Ack <- struct{}{}
	}
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var n, m int
	fmt.Fscan(reader, &n, &m)

	server := make(chan ServerRequest)

	clients := make([]*Client, n)

	// Create clients
	for i := 0; i < n; i++ {

		clients[i] = &Client{
			ID:       i,
			Document: []rune{},
			Buffer:   []Operation{},
			Commands: make(chan Command),
			Incoming: make(chan Message),
		}

		go clientRoutine(clients[i], server)
	}

	// Start server
	go serverRoutine(n, clients, server)

	// Read commands
	for i := 0; i < m; i++ {

		var command string
		fmt.Fscan(reader, &command)

		switch strings.ToUpper(command) {

		case INS:
			var id, pos int
			var char string

			fmt.Fscan(reader, &id, &pos, &char)

			runes := []rune(char)

			if len(runes) != 1 {
				fmt.Fprintln(os.Stderr, "Invalid character")
				return
			}

			resp := make(chan string)

			clients[id].Commands <- Command{
				Type: INS,
				Pos:  pos,
				Char: runes[0],
				Resp: resp,
			}

			<-resp

		case DEL:
			var id, pos int
			fmt.Fscan(reader, &id, &pos)

			resp := make(chan string)

			clients[id].Commands <- Command{
				Type: DEL,
				Pos:  pos,
				Resp: resp,
			}

			<-resp

		case "READ":
			var id int
			fmt.Fscan(reader, &id)

			resp := make(chan string)

			clients[id].Commands <- Command{
				Type: "READ",
				Resp: resp,
			}

			fmt.Printf("\"%s\"\n", <-resp)

		case "SYNC":

			// Synchronize clients in order
			for id := 0; id < n; id++ {

				resp := make(chan string)

				clients[id].Commands <- Command{
					Type: "SYNC",
					Resp: resp,
				}

				<-resp
			}
		}
	}
}
