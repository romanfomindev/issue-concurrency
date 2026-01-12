package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// Что выведет код?
// Как исправить?

func main() {
	var counter int64 = 0
	wg := sync.WaitGroup{}
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}

// 2 вариант
func main2() {
	counter := 0
	wg := sync.WaitGroup{}
	mu := sync.Mutex{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	fmt.Println(counter)
}
