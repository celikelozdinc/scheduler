package item

import (
	"fmt"
	"math"
	"math/rand"
	"sync"
	"time"
)

// type alias from wid to jid
type tuple map[int]int

type WorkItemContainer struct {
	registered     []*WorkItem
	registeredLock sync.RWMutex
	created        []int
	createdLock    sync.RWMutex
	inProgress     tuple
	inProgressLock sync.RWMutex
	completed      tuple
	completedLock  sync.RWMutex
}

func NewWorkItemContainer() *WorkItemContainer {
	return &WorkItemContainer{
		registered: []*WorkItem{},
		created:    []int{},
		inProgress: tuple{},
		completed:  tuple{},
	}
}

func (wic *WorkItemContainer) Register(wi *WorkItem) {
	wic.registeredLock.Lock()
	wic.registered = append(wic.registered, wi)
	wic.registeredLock.Unlock()

	wic.createdLock.Lock()
	wic.created = append(wic.created, wi.wid)
	wic.createdLock.Unlock()
}

func (wic *WorkItemContainer) GetByWid(wid int) *WorkItem {
	wic.registeredLock.RLock()
	defer wic.registeredLock.RUnlock()
	for _, wi := range wic.registered {
		if wi.wid == wid {
			return wi
		}
	}
	return nil
}

func (wic *WorkItemContainer) PrintCreated() {
	wic.createdLock.RLock()
	defer wic.createdLock.RUnlock()
	for _, wid := range wic.created {
		fmt.Println("Created WorkItem:")
		if wid := wic.GetByWid(wid); wid != nil {
			fmt.Print("\t\t")
			wid.Println()
		}
	}
}

func (wic *WorkItemContainer) PopulateFor(duration time.Duration) {
	period := time.After(1 * time.Second)
	done := time.After(duration)
	for {
		select {
		case <-period:
			fmt.Println("Populating WorkItem")
			wid := rand.Intn(math.MaxInt)
			wic.Register(NewWorkItem(wid))
			period = time.After(1 * time.Second)
		case <-done:
			fmt.Println("Done Populating WorkItems")
			wic.PrintCreated()
			return
		default:
			continue
		}
	}

}
