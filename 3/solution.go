package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// надо подумать что выведет код
func main() {
	runtime.GOMAXPROCS(20) // сколько работает логических процессоров
	MAX_TASKS := 10_000

	wg := &sync.WaitGroup{}
	wg.Add(MAX_TASKS)

	start := time.Now()
	for range MAX_TASKS {
		go worker(wg)
	}

	wg.Wait()
	fmt.Println(time.Since(start))
}

/**
РЕШЕНИЕ
Надо знание планировщика для начала :(
Если runtime.GOMAXPROCS(1) - работает один логический процессор


*/
