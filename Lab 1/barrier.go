//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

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

//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Lambert C00192497 (c00192497@setu.ie)
// Issues: N/A
// Students Assisted: Amelia Hamulewicz, Dorian Nowacki, Adam Noonan
//--------------------------------------------

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

// crucial!!!! must be a buffered channel so the final routine
// can send the signal without needing a receiver immediately,
// and reading the signal to back to begin the chain
var barrier = make(chan struct{}, 1)
var count = 0

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, wg *sync.WaitGroup, countLock *sync.Mutex) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A

	// lock count then increment and unlock when done
	countLock.Lock()
	count++

	if count == 10 {
		// when final routine arrives, send signal that barrier is open
		barrier <- struct{}{} //signal
	}
	countLock.Unlock()
	// wait until barrier is open, when barrier does open, the final routine
	// reads that it sent the signal, which gets sent to the next routine, beginning the chain
	<-barrier //wait
	// remaining routines send signal
	barrier <- struct{}{}

	fmt.Println("Part B", goNum)

	wg.Done()
	return true
}

func main() {
	totalRoutines := 10
	var wg sync.WaitGroup
	var countLock sync.Mutex

	wg.Add(totalRoutines)
	//we will need some of these
	// Helped Amelia w/ understanding this concept and why context is here
	ctx := context.TODO()
	var theLock sync.Mutex
	sem := semaphore.NewWeighted(int64(totalRoutines))
	theLock.Lock()
	sem.Acquire(ctx, 1)
	for i := range totalRoutines { //create the go Routines here
		// pass in address of the mutex
		go doStuff(i, &wg, &countLock)
	}
	sem.Release(1)
	theLock.Unlock()

	wg.Wait() //wait for everyone to finish before exiting
}
