//readerswriters.go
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
// along with this program.  If not, see <http://gnu.org>.

// --------------------------------------------
// Author: Mark Lambert (c00192497@setu.ie)
// Created on 2/12/2026
// -------------------------------------------

//implements the Readers Writers problem using a shared
//integer value, a reader count and a turnstile barrier

// Package main contains the Readers Writers concurrency lab solution
package main

import (
	"fmt"
	"sync"
)

// shared value that readers read and writers update
var sharedValue int

// protects readerCount
var readerCount int

// turnstile makes arriving writers wait behind readers already waiting
var turnstile sync.Mutex

// protects readerCount
var mutex sync.Mutex

// only one writer can access the shared value at a time
var readWriteMutex sync.Mutex

// reader reads the shared value while allowing other readers to run
func reader(index int, wg *sync.WaitGroup) {
	for {
		// pass through the turnstile; this lets a waiting writer
		// block new readers from entering
		turnstile.Lock()
		turnstile.Unlock()

		// update the number of active readers
		mutex.Lock()
		readerCount++

		// first reader blocks writers
		if readerCount == 1 {
			readWriteMutex.Lock()
		}
		mutex.Unlock()

		fmt.Println("Reader", index, "read value", sharedValue)

		// reader is finished, update the count
		mutex.Lock()
		readerCount--

		// last reader allows writers back in
		if readerCount == 0 {
			readWriteMutex.Unlock()
		}
		mutex.Unlock()
	}
}

// writer updates the shared value while preventing readers from accessing it
func writer(index int, wg *sync.WaitGroup) {
	for {
		// enter the turnstile, blocking new readers
		turnstile.Lock()

		// wait until there are no active readers
		readWriteMutex.Lock()

		sharedValue++
		fmt.Println("Writer", index, "wrote value", sharedValue)

		// release the shared value andd reader let through again
		readWriteMutex.Unlock()
		turnstile.Unlock()
	}
}

// main runs the readerswriters concurrency example
func main() {
	numReaders := 10
	numWriters := 10

	var wg sync.WaitGroup
	wg.Add(numReaders + numWriters)

	// start readers
	for i := range numReaders {
		go reader(i, &wg)
	}

	// start writers
	for i := range numWriters {
		go writer(i, &wg)
	}

	// readers and writers keep running so wait group waits
	wg.Wait()
}
