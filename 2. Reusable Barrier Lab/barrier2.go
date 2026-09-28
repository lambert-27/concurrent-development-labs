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
// Modified by: Mark Lambert (c00192497@setu.ie)
// Description:
// A simple barrier implemented using mutex and unbuffered channel
// Issues:
// None I hope
//1. Change mutex to atomic variable
//2. Make it a reusable barrier
//--------------------------------------------

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, arrived *int, max int, wg *sync.WaitGroup,
	sharedLock *atomic.Int64, outerDoor chan bool, innerDoor chan bool) bool {

	time.Sleep(time.Second)
	fmt.Println("Part A", goNum)
	//we wait here until everyone has completed part A
	// add one to atomic variable

	if sharedLock.Add(1) == int64(max) { //last to arrive -signal others to go
		outerDoor <- true // make sure outer is locked first
		<-innerDoor       // once outer is shut, open inner
	} else { //not all here yet we wait until signal
		innerDoor <- true
		<-innerDoor
	} //end of if-else

	if sharedLock.Add(-1) == 0 {
		innerDoor <- true //close inner door first
		<-outerDoor       //open outer door
	} else {
		outerDoor <- true
		<-outerDoor
	}

	fmt.Println("PartB", goNum)
	wg.Done()
	return true
} //end-doStuff

func main() {
	totalRoutines := 10
	arrived := 0
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	var lock atomic.Int64
	outerDoor := make(chan bool, 1) //use unbuffered channel in place of semaphore
	innerDoor := make(chan bool, 1)

	// lock outer door first
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, &arrived, totalRoutines, &wg, &lock, outerDoor, innerDoor)
	}
	wg.Wait() //wait for everyone to finish before exiting
} //end-main
