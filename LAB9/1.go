package main

import "fmt"

type Op struct {
	Type string // "ins", "del" sau "noop"
	Pos  int
	Char rune
	ID   int // clientul care a creat operatia
}

type Message struct {
	Type  string
	Op    Op
	Text  string
	Reply chan Message
}

// IT(a, b): a adaptata ca sa fie aplicata dupa b
func IT(a, b Op) Op {
	if a.Type == "noop" || b.Type == "noop" {
		return a
	}

	switch {
	case a.Type == "ins" && b.Type == "ins":
		// la pozitii egale e primul clientul cu id mai mic
		if b.Pos < a.Pos || (b.Pos == a.Pos && b.ID < a.ID) {
			a.Pos++
		}
	case a.Type == "ins" && b.Type == "del":
		if b.Pos < a.Pos {
			a.Pos--
		}
	case a.Type == "del" && b.Type == "ins":
		if b.Pos <= a.Pos {
			a.Pos++
		}
	case a.Type == "del" && b.Type == "del":
		if b.Pos < a.Pos {
			a.Pos--
		} else if b.Pos == a.Pos {
			a.Type = "noop" // caracterul e deja sters
		}
	}
	return a
}

func apply(doc []rune, op Op) []rune {
	switch op.Type {
	case "ins":
		doc = append(doc[:op.Pos], append([]rune{op.Char}, doc[op.Pos:]...)...)
	case "del":
		doc = append(doc[:op.Pos], doc[op.Pos+1:]...)
	}
	return doc
}

func server(srv chan Message, clients []chan Message) {
	var doc []rune

	for msg := range srv {
		// fara intarzieri, operatia vine din starea curenta a serverului, nu o transformam
		doc = apply(doc, msg.Op)

		ack := make(chan Message)
		for j := range clients {
			if j != msg.Op.ID {
				clients[j] <- Message{Type: "REMOTE", Op: msg.Op, Reply: ack}
				<-ack
			}
		}
		msg.Reply <- Message{Type: "OK"}
	}
}

func client(id int, clients []chan Message, srv chan Message) {
	var doc []rune
	var buffer []Op // operatii pe care serverul nu le a vazut inca

	for msg := range clients[id] {
		switch msg.Type {
		case "LOCAL":
			doc = apply(doc, msg.Op)
			buffer = append(buffer, msg.Op)
			msg.Reply <- Message{Type: "OK"}

		case "READ":
			msg.Reply <- Message{Type: "OK", Text: string(doc)}

		case "SYNC":
			ok := make(chan Message)
			for _, op := range buffer {
				srv <- Message{Type: "OP", Op: op, Reply: ok}
				<-ok
			}
			buffer = nil
			msg.Reply <- Message{Type: "OK"}

		case "REMOTE":
			S := msg.Op
			newBuffer := []Op{}
			for _, L := range buffer {
				newBuffer = append(newBuffer, IT(L, S)) // pentru server
				S = IT(S, L)                            // pentru replica locala
			}
			buffer = newBuffer
			doc = apply(doc, S)
			msg.Reply <- Message{Type: "OK"}
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	srv := make(chan Message)
	clients := make([]chan Message, n)
	for i := range clients {
		clients[i] = make(chan Message)
	}

	go server(srv, clients)
	for i := 0; i < n; i++ {
		go client(i, clients, srv)
	}

	reply := make(chan Message)

	for k := 0; k < m; k++ {
		var cmd string
		fmt.Scan(&cmd)

		switch cmd {
		case "INS":
			var id, pos int
			var c string
			fmt.Scan(&id, &pos, &c)
			// []rune ca sa mearga si cu caractere UTF-8 pe mai multi bytes
			clients[id] <- Message{Type: "LOCAL", Op: Op{Type: "ins", Pos: pos, Char: []rune(c)[0], ID: id}, Reply: reply}
			<-reply

		case "DEL":
			var id, pos int
			fmt.Scan(&id, &pos)
			clients[id] <- Message{Type: "LOCAL", Op: Op{Type: "del", Pos: pos, ID: id}, Reply: reply}
			<-reply

		case "READ":
			var id int
			fmt.Scan(&id)
			clients[id] <- Message{Type: "READ", Reply: reply}
			fmt.Printf("\"%s\"\n", (<-reply).Text)

		case "SYNC":
			for id := 0; id < n; id++ {
				clients[id] <- Message{Type: "SYNC", Reply: reply}
				<-reply
			}
		}
	}
}
