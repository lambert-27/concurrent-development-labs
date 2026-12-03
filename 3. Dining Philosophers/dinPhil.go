// Dining Philosophers implementation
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
// An implementation of the Dining Philosophers Problem
// Issues:
//--------------------------------------------

// Package main contains the Dining Philosophers concurrency lab solution
package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// think pauses for a random time and reports that the philosopher is thinking
func think(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was thinking")
}

// eat pauses for a random time and reports that the philosopher is eating
func eat(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was eating")
}

// getForks acquires both forks while limiting how many philosophers compete
func getForks(index int, forks map[int]chan bool, footman chan struct{}) {
	// limit the number of philosophers competing for forks at the same time
	footman <- struct{}{}
	fmt.Printf("Philosopher %d waiting for fork\n", index)
	forks[index] <- true
	fmt.Printf("Philosopher %d is now forked\n", index)
	forks[(index+1)%5] <- true
}

// putForks releases both forks and notifies the footman
func putForks(index int, forks map[int]chan bool, footman chan struct{}) {
	// take back both fork signals and free a place for another philosopher
	<-forks[index]
	<-forks[(index+1)%5]
	<-footman
}

// doPhilStuff repeats the think, acquire forks, eat, and release cycle
func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool, footman chan struct{}) {
	// wg.Done beneath the for was unreaachable code because the for runs forever
	// adding defer wg.Done to the top lets the program run forever with no
	// unreachable code
	defer wg.Done()
	// each philosopher repeats the think, acquire, eat and release cycle
	for {
		think(index)
		getForks(index, forks, footman)
		eat(index)
		putForks(index, forks, footman)
	}
}

// main runs the dinPhil concurrency example
func main() {
	var wg sync.WaitGroup
	philCount := 5
	wg.Add(philCount)
	//deadlock is impossible with 4 philosophers, so use multiplex init to 4
	footman := make(chan struct{}, philCount-1)

	forks := make(map[int]chan bool)
	for k := range philCount {
		// each buffered channel represents one fork that only one philosopher can hold
		forks[k] = make(chan bool, 1)
	} //set up forks
	for N := range philCount {
		go doPhilStuff(N, &wg, forks, footman)
	} //start philosophers
	wg.Wait() //wait here until everyone (10 go routines) is done

} //main
