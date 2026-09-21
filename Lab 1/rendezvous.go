package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// --------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by: Mark Lambert C00192497
// c00192497@setu.ie
// 18/09/2026
// Students Assisted: Amelia Hamulewicz, Dorian Nowacki, Adam Noonan, Ariel Fajimiyo
// -------------------------------------------
// Global variables shared between functions --A BAD IDEA

// Updated method signature so that there is no longer any global variables, instead use pointers
func WorkWithRendezvous(wg *sync.WaitGroup, Num int, aArrived chan struct{}, bArrived chan struct{}) bool {
	var X time.Duration
	X = time.Duration(rand.IntN(5))

	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Part A", Num)
	//Rendezvous here
	// a sends signal
	aArrived <- struct{}{}

	// b waits
	<-bArrived
	fmt.Println("PartB", Num)

	wg.Done()
	return true
}

func main() {
	var wg sync.WaitGroup
	threadCount := 5
	var aArrived = make(chan struct{})
	var bArrived = make(chan struct{})

	wg.Add(threadCount)
	for N := range threadCount {
		// pass in the two semaphores to the function (pointers!)
		go WorkWithRendezvous(&wg, N, aArrived, bArrived)
		// noticed this forced routine creation to happen one at a time,
		// since spawning the next routine has to wait for the previous one's
		// aArrived signal
		//<-aArrived
	}

	// All a's wait for b
	for range threadCount {
		<-aArrived
	}
	// Signal all bArrived for a
	for range threadCount {
		bArrived <- struct{}{}
	}

	wg.Wait() //wait here until everyone (10 go routines) is done
}
