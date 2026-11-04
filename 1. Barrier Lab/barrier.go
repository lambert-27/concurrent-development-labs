//Barrier.go implementation
//Copyright (C) 2024 Mark Lambert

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

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, wg *sync.WaitGroup, countLock *sync.Mutex, count *int, barrier chan struct{}) bool {
	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A

	// count tracks how many routines have reached the first barrier
	// lock count then incerment and unlock when done reading in if
	countLock.Lock()
	*count++

	// each routine passes the channel token on so no routine can move to part B early
	// last a routine releases
	if *count == 10 {
		countLock.Unlock()
		<-barrier
	} else {
		countLock.Unlock()
		barrier <- struct{}{}
		<-barrier
	}
	// after the first barrier the routines count down as they finish the shared section
	countLock.Lock()
	*count--
	//check if last B routine
	if *count == 0 {
		countLock.Unlock()
		// the final routine sends the token that lets the remaining routines leave the second barrier
		barrier <- struct{}{}
	} else {
		//ADDED ELSE block for the b's to send and release
		//until decremented to last go routine
		countLock.Unlock()
		barrier <- struct{}{}
		<-barrier
	}
	fmt.Println("Part B", goNum)

	wg.Done()
	return true
}

func main() {
	totalRoutines := 10
	var wg sync.WaitGroup
	var countLock sync.Mutex
	var barrier = make(chan struct{})
	var count = 0

	// wait until every routine has completed both parts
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
		go doStuff(i, &wg, &countLock, &count, barrier)
	}
	sem.Release(1)
	theLock.Unlock()

	wg.Wait() //wait for everyone to finish before exiting
}
