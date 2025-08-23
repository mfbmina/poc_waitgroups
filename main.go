package main

import (
	"math/rand/v2"
	"sync"
	"time"
)

func main() {
	Before1_25()
	After1_25()
}

func Before1_25() {
	r := rand.IntN(10)
	wg := sync.WaitGroup{}
	wg.Add(1)
	go doSomethingTheOldWay(&wg, r)
	wg.Wait()
}

func After1_25() {
	r := rand.IntN(10)
	wg := sync.WaitGroup{}
	wg.Go(func() { doSomethingTheNewWay(r) })
	wg.Wait()
}

func doSomethingTheOldWay(wg *sync.WaitGroup, sleep int) {
	defer wg.Done()

	time.Sleep(time.Duration(sleep) * time.Second)
}

func doSomethingTheNewWay(sleep int) {
	time.Sleep(time.Duration(sleep) * time.Second)
}
