package main

import (
	"fmt"
	"sync"
	"time"
)

// Задача: Доработайте функцию ready() так, чтобы все бегуны
// стартовали одновременно только после того, как функция Stready() произнесет "МАРШ!".

// Htfkbpjdfnm  sync.Cond

func runnerStart() {
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	cond := sync.NewCond(&mu)
	started := false

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go ready(i, &wg, cond, &started)
	}

	Stready(cond, &started)
	wg.Wait()
}

func Stready(cond *sync.Cond, started *bool) {
	// Функция должна обеспечить, чтобы все горутины started
	// одновременно после вызова этой функции
	fmt.Println("На старт...")
	time.Sleep(1 * time.Second)
	fmt.Println("Внимание...")
	time.Sleep(1 * time.Second)
	fmt.Println("МАРШ!")
	cond.L.Lock()
	*started = true
	cond.Broadcast()
	cond.L.Unlock()
}

func ready(id int, wg *sync.WaitGroup, cond *sync.Cond, started *bool) {
	fmt.Printf("Бегун %d на стартовой позиции\n", id)

	cond.L.Lock()
	for !*started {
		fmt.Println("Waiting...")
		cond.Wait()
		fmt.Println("Signal...")
	}
	cond.L.Unlock()
	// TODO: Бегун ждет команды "МАРШ!"

	// Старт!
	fmt.Printf("Бегун %d начал бег!\n", id)
	time.Sleep(time.Duration(id+1) * time.Second) // Имитация бега
	fmt.Printf("Бегун %d финишировал!\n", id)
	wg.Done()
}

func main() {
	runnerStart()
}
