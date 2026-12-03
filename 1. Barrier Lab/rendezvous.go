//Rendezvous.go Template Code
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
// Created on 30/9/2024
// Modified by: Mark Lambert
// 18/09/2026
// Students Assisted: Amelia Hamulewicz, Dorian Nowacki, Adam Noonan
// -------------------------------------------
// Package main contains the rendezvous concurrency lab solution
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Global variables shared between functions --A BAD IDEA

// WorkWithRendezvous runs both routines until they meet at the rendezvous
func WorkWithRendezvous(wg *sync.WaitGroup, Num int, aArrived chan struct{}, bArrived chan struct{}) bool {
	var X time.Duration
	X = time.Duration(rand.IntN(5))

	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Part A", Num)
	//Rendezvous here

	// each routine sends its arrival signal and waits for the other routine's signal
	if Num == 0 {
		// a sends signal (wiat for b)
		aArrived <- struct{}{}
		// b waits
		<-bArrived
	} else {
		bArrived <- struct{}{}
		<-aArrived
	}
	fmt.Println("PartB", Num)

	wg.Done()
	return true
}

// main runs the rendezvous concurrency example
func main() {
	var wg sync.WaitGroup
	threadCount := 2
	// buffered channels of 1 to prevent blocking when sender writes
	var aArrived = make(chan struct{}, 1)
	var bArrived = make(chan struct{}, 1)

	wg.Add(threadCount)
	// start both routines so each side of the rendezvous can meet
	for N := range threadCount {
		// pass in the two semaphores to the function
		go WorkWithRendezvous(&wg, N, aArrived, bArrived)
	}

	// wait until both routines have completed the rendezvous
	wg.Wait()
}
