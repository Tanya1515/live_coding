package main

import (
	"context"
	"fmt"
	"sync"
)

// Паттерн Worker Pool - основная идея заключается в том, что запускается
// некоторое множество горутин, которые ждут исполнения задач. Когда
// горутина выполнила некоторую задачу, горутина не завершается, а продолжает
// ждать, когда ей делегируют другую задачу. На этапе решения задачи на
// собеседовании нужно обговорить детали, на базе которых будет реализована задача:

// 1) Когда добавляется задача, а готовых воркеров либо нет, либо они все заняты,
// как должна вести себя программа: блокироваться или возвращать ошибку.
// 2) Как завершить воркер: при помощи контекста или при помощи контекста или
// при помощи shutdown - то есть дождаться, когда все воркеры завершаться.
// 3) Как быть с задачами, которые находятся в буфере?

func worker(ctx context.Context, in <-chan int, wg *sync.WaitGroup, out chan<- int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			return
		case value, ok := <-in:
			if !ok {
				return
			}
			select {
			case out <- value * 2:
			case <-ctx.Done():
				return
			}
		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	amountOfWorkers := 5
	in := make(chan int, amountOfWorkers)
	out := make(chan int, amountOfWorkers)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer close(in)
		defer wg.Done()
		for i := 0; i < 50; i++ {
			select {
			case <-ctx.Done():
				return
			case in <- i:
			}
		}
	}()

	for i := 0; i < amountOfWorkers; i++ {
		wg.Add(1)
		go worker(ctx, in, &wg, out)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	for num := range out {
		fmt.Println(num)
	}
}
