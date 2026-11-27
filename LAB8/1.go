package main

import "fmt"

const PRIMAR = 0

// Type = pasul din protocol (R1, R2, W1 ... W5)
type Message struct {
	Type  string
	From  int
	Value int
	Reply chan Message
}

func node(id int, nodes []chan Message) {
	x := 0

	var client chan Message // clientul care asteapta W5 de la noi
	acks := 0
	initiator := -1 // nodul caruia primarul ii trimite W5

	// apelata doar de primar
	startScriere := func(val, from int) {
		x = val
		initiator = from
		acks = len(nodes) - 1
		for j := range nodes {
			if j != id {
				nodes[j] <- Message{Type: "W3", From: id, Value: val}
			}
		}
		// n = 1: fara backup uri, nu vine niciun W4
		if acks == 0 {
			nodes[initiator] <- Message{Type: "W5", From: id}
		}
	}

	for msg := range nodes[id] {
		switch msg.Type {
		case "R1":
			msg.Reply <- Message{Type: "R2", From: id, Value: x}

		case "W1":
			client = msg.Reply
			if id == PRIMAR {
				startScriere(msg.Value, id)
			} else {
				nodes[PRIMAR] <- Message{Type: "W2", From: id, Value: msg.Value}
			}

		case "W2":
			startScriere(msg.Value, msg.From)

		case "W3":
			x = msg.Value
			nodes[msg.From] <- Message{Type: "W4", From: id}

		case "W4":
			acks--
			// varianta blocanta: W5 abia dupa toate ACK urile
			if acks == 0 {
				nodes[initiator] <- Message{Type: "W5", From: id}
			}

		case "W5":
			client <- Message{Type: "W5", From: id}
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	nodes := make([]chan Message, n)
	for i := range nodes {
		// buffer ca nodurile sa nu se blocheze trimitandu si mesaje unul altuia
		nodes[i] = make(chan Message, n+1)
	}
	for i := 0; i < n; i++ {
		go node(i, nodes)
	}

	reply := make(chan Message)

	for k := 0; k < m; k++ {
		var op string
		var id int
		fmt.Scan(&op, &id)

		if op == "R" {
			nodes[id] <- Message{Type: "R1", Reply: reply}
			fmt.Println((<-reply).Value)
		} else {
			var val int
			fmt.Scan(&val)
			nodes[id] <- Message{Type: "W1", Value: val, Reply: reply}
			<-reply // operatiile sunt secventiale: asteptam W5
		}
	}
}
