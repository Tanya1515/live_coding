package main

import (
	"context"
	"fmt"
)

// Pipeline - паттерн, при котором:

// 1) Создается некоторая функция

// 2) В рамках этой функции создается результирующий канал

// 3) Канал возвращается

// 4) Асинхронно начинается обработка некоторых данных

// Задание - необходимо реализовать pipeline следующего вида:
// 1) Отдельная функция генерирует числа от 1 до 10
// 2) Следующая функция прибавляет 10 к каждому из чисел
// 3) Следующая функция умножает каждое из чисел на 2
// 4) В main-функции каждое из чисел печатается в канал.

func gen(ctx context.Context) <-chan int {
	out := make(chan int, 5)
	go func() {
		defer close(out)
		for i := 1; i <= 10; i++ {
			select {
			case out <- i:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func add(ctx context.Context, in <-chan int, delta int) <-chan int {
	out := make(chan int, 5)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case n, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- n + delta:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func mul(ctx context.Context, in <-chan int, factor int) <-chan int {
	out := make(chan int, 5)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case n, ok := <-in:
				if !ok {
					return
				}
				select {
				case out <- n * factor:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for num := range mul(ctx, add(ctx, gen(ctx), 10), 2) {
		fmt.Println(num)
	}
}
