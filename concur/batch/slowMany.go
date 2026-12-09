package main

import (
	"fmt"
	"sync"
	"time"
)

func fetchMany(ints []int) map[int]string {
	t := time.NewTimer(100 * time.Millisecond)

	<-t.C
	m := make(map[int]string)
	for _, val := range ints {
		m[val] = "s"
	}

	return m
}

var lock [8]sync.Mutex
var cache [8]map[int]string

var idsLock sync.Mutex
var ids map[int]string

var first = sync.Mutex{}

func controlThread() {
	first.Lock()
	t := time.NewTimer(35 * time.Millisecond)
	for true {
		<-t.C
		idsLock.Lock()
		var args []int
		for k := range ids {
			args = append(args, k)
		}
		m := fetchMany(args)
		clear(ids)
		for k := range m {
			lock[k%8].Lock()
			cache[k%8][k] = m[k]
			lock[k%8].Unlock()
		}

		first.Unlock()
		t.Reset(15 * time.Millisecond)
		<-t.C
		t.Reset(35 * time.Millisecond)
		first.Lock()
		idsLock.Unlock()
	}
}

func get(id int) string {
	lock[id%8].Lock()
	if val, ok := cache[id%8][id]; ok {
		lock[id%8].Unlock()
		return val
	}
	lock[id%8].Unlock()

	idsLock.Lock()
	ids[id] = ""
	idsLock.Unlock()

	first.Lock()
	// jsut a barrier basically
	first.Unlock()

	lock[id%8].Lock()
	defer lock[id%8].Unlock()
	val := cache[id%8][id]
	return val
}

func init() {
	ids = make(map[int]string)

	for i := range 8 {
		cache[i] = make(map[int]string)
	}
}

func main() {
	wg := sync.WaitGroup{}
	t := time.NewTimer(2 * time.Millisecond)

	wg.Go(func() { controlThread() })
	<-t.C
	for i := range 4 {
		wg.Go(func() { fmt.Println(get(i)) })
	}
	t.Reset(45 * time.Millisecond)
	<-t.C
	for i := 2; i < 6; i++ {
		wg.Go(func() { fmt.Println(get(i)) })
	}

	wg.Wait()
}
