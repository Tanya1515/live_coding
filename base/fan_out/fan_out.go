package main

import (
	"context"
	"fmt"
	"sync"
)

// Fan_out - паттерн, который разделяет один канал на несколько.

// Алгоритм:
// 1) Создали результирующие каналы
// 2) Вернули массив результирующих каналов
// 3) Асинхронно начинаем писать данные в каналы

func fanOut[T any](ctx context.Context, inputCh <-chan T, n int) []<-chan T {
	result := make([]chan T, n)
	readOnly := make([]<-chan T, n)

	for i := range result {
		ch := make(chan T)
		result[i] = ch
		readOnly[i] = ch
	}

	go func() {
		defer func() {
			for i := range result {
				close(result[i])
			}
		}()

		idx := 0

		for {
			select {
			case <-ctx.Done():
				return
			case value, ok := <-inputCh:
				if !ok {
					return
				}

				select {
				case <-ctx.Done():
					return
				case result[idx] <- value:
					idx = (idx + 1) % n
				}
			}
		}
	}()

	return readOnly
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	inputChan := make(chan int)
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(inputChan)
		for i := 0; i < 50; i++ {
			inputChan <- i
		}
	}()
	channels := fanOut(ctx, inputChan, 5)

	for ind, channel := range channels {
		wg.Add(1)

		go func(ind int) {
			defer wg.Done()
			for num := range channel {
				fmt.Printf("Data from channel %d: %d\n", ind, num)
			}
		}(ind)
	}

	wg.Wait()
}
