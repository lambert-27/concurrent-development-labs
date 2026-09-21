package main

import (
	"fmt"
	"sync"
)

// --------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Lambert C00192497
// c00192497@setu.ie
// 21/09/2026
// -------------------------------------------

// Global variables shared between functions --A BAD IDEA
var wg sync.WaitGroup
var total int64

func adds(n int, theLock *sync.Mutex) bool {
	// loop n times, incrementing the total each time
	for i := 0; i < n; i++ {
		// lock variable to ensure nobody else accesses
		theLock.Lock()
		total++
		// unlock when finished
		theLock.Unlock()
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

func main() {

	//theLock will be passed by reference between go routines
	//better than using a global variable
	var theLock sync.Mutex

	total = 0
	//the waitgroup is used as a barrier
	// init it to number of go routines
	wg.Add(10)

	//for loop using range option
	for i := range 10 {
		//starting
		fmt.Println(i)
		// ten threads will execute, each one incrementing to the count 1000 times
		go adds(1000, &theLock)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total)
}
