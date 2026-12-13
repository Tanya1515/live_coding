package main

import (
	"fmt"
	"sync"
	"time"
)

/*

Broadcast работает следующим образом:

1) После вызова cond.Broadcast() все спящие горутины переходят в состояние готовности (runnable).
2) Каждая из них на выходе из состояния Wait пытается захватить мьютекс.
3) Поскольку мьютекс только один, горутины будут захватывать его по очереди.
Сначала первая горутина войдет в критическую секцию, выполнит работу6 переключится в Wait,
затем вторая и так далее.

Важный момент: после Unlock() начинается конкуренция за мьютекс.
В случае с broadcast не все горутины смогут выполнить работу, поскольку основная горутина
(инициирующая сигнал) может раньше залочить мьютекс.

*/

func main() {
	var mu sync.Mutex
	cond := sync.NewCond(&mu)

	started := false

	const workers = 5

	for i := 0; i < workers; i++ {
		go func(id int) {
			cond.L.Lock()
			defer cond.L.Unlock()

			for !started {
				cond.Wait() // атомарно: Unlock → sleep → Lock
			}

			fmt.Printf("worker %d: go!\n", id)
		}(i)
	}

	time.Sleep(100 * time.Millisecond)

	cond.L.Lock()
	started = true   // меняем состояние под локом
	cond.Broadcast() // будим всех, кто спит в Wait
	cond.L.Unlock()  // отпускаем лок — теперь они смогут его взять

	time.Sleep(100 * time.Millisecond)
}
