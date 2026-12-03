//Barrier Struct
//Copyright (C) 2026 Mark Lambert

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Mark Lambert (c00192497@setu.ie)
// Created on 28/09/2026
// Description:
// A struct for barrier and accompanying functions
// --------------------------------------------

// Package main contains the barrierStruct concurrency lab solution
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Create a barrier data type
type barrier struct {
	theChan chan bool
	theLock sync.Mutex
	total   int
	count   int
}

// createBarrier creates a barrier for the given number of goroutines
func createBarrier(N int) *barrier {
	theBarrier := barrier{
		theChan: make(chan bool),
		total:   N,
		count:   0,
	}
	// removed bug passing Mutex by value
	return &theBarrier
}

// wait blocks until all goroutines have reached the barrier
func (b *barrier) wait() {
	// protect the arrival count while routines meet at barrier
	b.theLock.Lock()
	b.count++
	if b.count == b.total {
		b.theLock.Unlock()
		// the final arrival waits until every other routine has sent its arrival signal
		for _ = range b.total - 1 {
			<-b.theChan
		}
	} else {
		b.theLock.Unlock()
		// tell the final arrival that this routine is waiting at the barrier
		b.theChan <- true
	}
} //wait

// WorkWithRendezvous demonstrates concurrent work coordinated by a rendezvous
func WorkWithRendezvous(wg *sync.WaitGroup, Num int, theBarrier *barrier) bool {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Part A", Num)
	//Rendezvous here
	// each routine waits at the shared barrier before starting part B
	theBarrier.wait()
	fmt.Println("PartB", Num)
	wg.Done()
	return true
}

// main runs the barrierStruct concurrency example
func main() {
	var wg sync.WaitGroup
	theBarrier := createBarrier(5)
	threadCount := 5

	wg.Add(threadCount)
	// start the full group that must arrive at the barrier
	for N := range threadCount {
		go WorkWithRendezvous(&wg, N, theBarrier)
	}
	wg.Wait() //wait here until everyone (5 go routines) is done
}
