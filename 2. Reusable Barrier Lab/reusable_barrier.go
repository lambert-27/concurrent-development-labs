//Reusable Barrier implementation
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

//--------------------------------------------
// Author: Mark Lambert (c00192497@setu.ie)
// Created on 28/09/2026
// Description:
// An implementation of a reusable barrier
//--------------------------------------------

// Package main contains the Reusable Barrier concurrency lab solution
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// doStuff runs Part A, waits for all 10 goroutines at the barrier, then runs Part B, then loops for rounds amount
func doStuff(goNum int, max int, rounds int, wg *sync.WaitGroup,
	sharedLock *atomic.Int64, outerDoor chan bool, innerDoor chan bool) bool {

	// loop for no. of rounds to make sure it is reusable
	for round := 1; round <= rounds; round++ {
		// sleep to prevent part 2 a's printing while part 1 b's print
		time.Sleep(time.Second)
		fmt.Println("Part A", goNum, "barrier round: ", round)
		//we wait here until everyone has completed part A
		// add one to atomic variable
		// the atomic count records how many routines have reached the first gate
		if sharedLock.Add(1) == int64(max) { //last to arrive of a's -signal others to go
			outerDoor <- true // make sure outer is open (then leave) FOR LAST ROUTINE
			<-innerDoor       // send signal to remaining routines that they can now leave
		} else { //not all here yet we wait until signal
			innerDoor <- true // open the inner door and go through
			<-innerDoor       // close behind
		} //end of if-else

		// count down as routines pass the second gate so the final routine can reset the doors
		if sharedLock.Add(-1) == 0 { // last of b's
			innerDoor <- true // close inner door first (LAST ROUTINE)!!!
			<-outerDoor       // close behind
		} else {
			outerDoor <- true // leave out through outer door
			<-outerDoor       // close behind
		}
		fmt.Println("PartB", goNum, "barrier round: ", round)
	}
	wg.Done()
	return true
} //end-doStuff

// main runs the reusable_barrier concurrency example
func main() {
	totalRoutines := 10
	// rounds are 2 to make sure barrier IS reusaable
	rounds := 2
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	var lock atomic.Int64
	outerDoor := make(chan bool, 1)
	innerDoor := make(chan bool, 1)

	innerDoor <- true // inner door is open for first routine

	// all routines share the same counter and gates to meet at the barrier
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, totalRoutines, rounds, &wg, &lock, outerDoor, innerDoor)
	}
	wg.Wait() //wait for everyone to finish before exiting
} //end-main
