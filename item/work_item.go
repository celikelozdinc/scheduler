package item

import (
	"fmt"
	"sync"
	"time"
)

type WorkItem struct {
	sync.RWMutex
	wid         int
	created     time.Time
	started     time.Time
	completed   time.Time
	delay       time.Duration
	isCompleted bool
}

func NewWorkItem(wid int) *WorkItem {
	return &WorkItem{
		wid:         wid,
		created:     time.Now(),
		isCompleted: false,
	}
}

func (wi *WorkItem) Get() WorkItem {
	wi.RLock()
	defer wi.RUnlock()
	return WorkItem{
		wid:         wi.wid,
		created:     wi.created,
		started:     wi.started,
		completed:   wi.completed,
		delay:       wi.completed.Sub(wi.started),
		isCompleted: wi.isCompleted,
	}
}

func (wi *WorkItem) Println() {
	wi.RLock()
	defer wi.RUnlock()
	fmt.Printf("Wid:=%d | Created=%s | Started=%s | Completed=%s | Delay=%s | IsCompleted=%v",
		wi.wid, wi.created.String(), wi.started.String(), wi.completed.String(), wi.completed.Sub(wi.started).String(), wi.isCompleted)
	fmt.Println()
}
