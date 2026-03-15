package main

import (
	"sync"
	"time"

	"github.com/scheduler/item"
)

func main() {
	container := item.NewWorkItemContainer()
	duration := 5 * time.Second

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		container.PopulateFor(duration)
		defer wg.Done()
	}()
	wg.Wait()
}
