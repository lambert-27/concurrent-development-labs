// Package main contains the Atomic concurrency lab example.
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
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

// addsAtomic adds one to the shared atomic total n times
func addsAtomic(n int, total *atomic.Int64) bool {
	// loop n times, adding 1 to the count n times
	for i := 0; i < n; i++ {
		total.Add(1)
	}
	wg.Done() //let waitgroup know we have finished
	return true
}

// main starts goroutines that increment and print the atomic total
func main() {

	var total atomic.Int64

	//for loop using range option
	for i := range 10 {
		//the waitgroup is used as a barrier
		// init it to number of go routines
		wg.Add(1)
		fmt.Println("go Routine ", i)
		// adds atomic passes in an int n and the address of the atomic variable
		go addsAtomic(1000, &total)
	}
	wg.Wait() //wait here until everyone (10 go routines) is done
	fmt.Println(total.Load())

}
