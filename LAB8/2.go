package main

import "fmt"

type Message struct {
	Type  string
	From  int
	Value int
	Reply chan Message
}

func node(id int, nodes []chan Message) {
	x := 0
	primar := 0 // fiecare nod stie cine e primarul curent

	var client chan Message
	valNoua := 0 // o scriem dupa ce vine x prin TRANSFER
	acks := 0

	for msg := range nodes[id] {
		switch msg.Type {
		case "R1":
			// poate fi o valoare expirata pana la SYNC
			msg.Reply <- Message{Type: "R2", From: id, Value: x}

		case "W1":
			if id == primar {
				x = msg.Value
				msg.Reply <- Message{Type: "W3", From: id}
			} else {
				// W2: cerem vechiului primar x si dreptul de coordonare
				client = msg.Reply
				valNoua = msg.Value
				nodes[primar] <- Message{Type: "W2", From: id}
			}

		case "W2":
			primar = msg.From
			nodes[msg.From] <- Message{Type: "TRANSFER", From: id, Value: x}

		case "TRANSFER":
			x = msg.Value
			primar = id

			// anuntam noul primar inainte sa confirmam clientului, ca toti sa
			// il stie la urmatoarea operatie (vechiul primar il stie deja din W2)
			for j := range nodes {
				if j != id && j != msg.From {
					nodes[j] <- Message{Type: "PRIMAR", From: id}
				}
			}

			// W3: confirmam imediat, backup urile raman cu valoarea veche
			x = valNoua
			client <- Message{Type: "W3", From: id}

		case "PRIMAR":
			primar = msg.From

		case "SYNC":
			if id != primar {
				nodes[primar] <- msg // forward, Reply ramane acelasi
				break
			}

			client = msg.Reply
			acks = len(nodes) - 1
			for j := range nodes {
				if j != id {
					nodes[j] <- Message{Type: "W4", From: id, Value: x}
				}
			}
			if acks == 0 {
				client <- Message{Type: "SYNC_OK", From: id}
			}

		case "W4":
			x = msg.Value
			nodes[msg.From] <- Message{Type: "W5", From: id}

		case "W5":
			acks--
			if acks == 0 {
				client <- Message{Type: "SYNC_OK", From: id}
			}
		}
	}
}

func main() {
	var n, m int
	fmt.Scan(&n, &m)

	nodes := make([]chan Message, n)
	for i := range nodes {
		nodes[i] = make(chan Message, n+1)
	}
	for i := 0; i < n; i++ {
		go node(i, nodes)
	}

	reply := make(chan Message)

	for k := 0; k < m; k++ {
		var op string
		fmt.Scan(&op)

		switch op {
		case "R":
			var id int
			fmt.Scan(&id)
			nodes[id] <- Message{Type: "R1", Reply: reply}
			fmt.Println((<-reply).Value)

		case "W":
			var id, val int
			fmt.Scan(&id, &val)
			nodes[id] <- Message{Type: "W1", Value: val, Reply: reply}
			<-reply

		case "SYNC":
			// clientul nu stie primarul; nodul 0 il trimite mai departe
			nodes[0] <- Message{Type: "SYNC", Reply: reply}
			<-reply
		}
	}
}
