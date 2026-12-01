package main

import "fmt"

func main() {
	var n, target int
	fmt.Scan(&n, &target)

	v := make([]int, n)
	for i := range v {
		fmt.Scan(&v[i])
	}

	// valoare -> indice; pentru fiecare v[i] cautam complementul deja vazut => O(n)
	myMap := map[int]int{}

	for i := 0; i < n; i++ {
		if j, ok := myMap[target-v[i]]; ok {
			fmt.Println(j, i)
		}
		myMap[v[i]] = i
	}
}
