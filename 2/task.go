package main

import "fmt"

// Что выведет код?
// Как исправить?
func main() {
	counter := 0

	for i := 0; i < 10; i++ {
		go func() {
			counter++
		}()
	}
	fmt.Println(counter)
}
