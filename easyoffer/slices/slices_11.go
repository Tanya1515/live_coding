package main

import "fmt"

func main() {
	a := []int{1, 2}
	// создаем "новую" структуру для слайса,
	// но фактически будем ссылаться на тот же участок памяти.
	b := a[:]
	b = append(b, 3, 4, 5)
	b[0] = 2
	fmt.Println(a[0]) // 1
	fmt.Println(b)    // 2 2 3 4 5
}
