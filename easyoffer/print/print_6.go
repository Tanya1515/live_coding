package main

import (
	"fmt"
	"time"
)

const numRequests = 1000

var count int

func networkRequest() {
	time.Sleep(time.Millisecond)

	count++
}

func main() {
	// defer вычисляет, что необходимо отложить до последней пары скобок.
	// То есть в этом случае будет немедленно вызван timer, а при завершении main
	// исполняться будет функция, которая будет возвращена из timer.
	/*

			1. Сначала вызывается timer(), чтобы получить замыкание.
		    Внутри этой функции и срабатывает start := time.Now().
			closure := timer()

			2. А вот теперь мы откладываем выполнение этого замыкания.
			defer closure()

	*/
	defer timer()()

	for i := 0; i < numRequests; i++ {
		networkRequest()
	}
}

func timer() func() {
	start := time.Now()

	return func() {
		fmt.Printf("count %v took %v\n", count, time.Since(start)) // count 1000 took 1.280122523s
	}
}
