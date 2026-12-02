package main

import (
	"fmt"
	"sync"
	"time"
)

// --------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Lambert C00192497
// c00192497@setu.ie
// 21/09/2026
// -------------------------------------------

// make struct containing channel
// add init, acquire and release
type semaphore struct {
	theCounter chan struct{}
}

// Init initializes the semaphore struct with a buffered channel
func Init(max int) *semaphore {
	return &semaphore{
		theCounter: make(chan struct{}, max),
	}
}
func Acquire(sem *semaphore) {
	// semaphore sends signal
	sem.theCounter <- struct{}{}
}

func Release(sem *semaphore) {
	// wait
	<-sem.theCounter
}

func main() {
	maxGoroutines := 5
	//semaphore := make(chan struct{}, maxGoroutines)
	sem := Init(maxGoroutines)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			Acquire(sem)
			defer func() { Release(sem) }()
			// Simulate a task
			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}
