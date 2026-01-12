package main

import (
	"fmt"
	"sync"
)

// может что-то вывестись а может ничего не успеть
// горутины не синхронизированы
func main() {
	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fmt.Println(i)
		}()
	}

	wg.Wait()
}
