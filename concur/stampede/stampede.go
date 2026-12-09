package main

import (
	"fmt"
	"sync"
	"time"
)

var locks [8]sync.RWMutex
var cache [8]map[int]int
var sLock = sync.NewCond(&sync.Mutex{})
var working = make(map[int]struct{})

func expensive(n int) int {
	timer := time.NewTimer(3 * time.Second)

	<-timer.C
	fmt.Printf("Done %d\n", n)
	return n * 2
}

func doComputation(n int) int {
	sLock.L.Lock()
	_, ok := working[n]
	for ok {
		sLock.Wait()

		_, ok = working[n]
	}

	locks[n%8].RLock()
	m := cache[n%8]
	if val, ok := m[n]; ok {
		sLock.L.Unlock()
		locks[n%8].RUnlock()
		return val
	} else {
		working[n] = struct{}{}
	}
	locks[n%8].RUnlock()

	sLock.L.Unlock()
	val := expensive(n)
	sLock.L.Lock()

	locks[n%8].Lock()
	defer locks[n%8].Unlock()

	m[n] = val
	delete(working, n)

	sLock.L.Unlock()
	sLock.Broadcast()

	return val
}

func init() {
	for k := range cache {
		cache[k] = make(map[int]int)
	}
}
