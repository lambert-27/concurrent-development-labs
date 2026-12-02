//prodcon.go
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
// Created on 31/10/2026
// -------------------------------------------

//implements the Producer Consumer Problem using a buffered channel
//as the shared buffer of capacity 20
package main

import (
	"fmt"
	"sync"
)

const (
	bufferSize       = 20
	numThreads       = 50
	itemsPerProducer = 10
)

type Event struct {
	ID int
}

func (e Event) consume() {
	fmt.Printf("consumed event %d\n", e.ID)
}

// Creates events and adds them to buffer
func producer(id int, events chan<- Event, done *sync.WaitGroup) {
	defer done.Done()
	// producers add events until all buffer slots are full then wait for a consumer to free a slot
	for i := 0; i < itemsPerProducer; i++ {
		// Produce event and add to buffer
		events <- Event{ID: id*itemsPerProducer + i}
	}
}

// Takes events from buffer and consumes them
func consumer(events <-chan Event, done *sync.WaitGroup) {
	defer done.Done()
	// consumers share the channel and stop when it is closed after production ends
	for event := range events {
		// Consume from buffer
		event.consume()
	}
}

func main() {
	// buffered channel lets producers get ahead while there is room
	events := make(chan Event, bufferSize)

	// Launch the threads
	var consumers sync.WaitGroup
	consumers.Add(numThreads)
	// start consumers before producers so events can be received as they are sent
	for i := 0; i < numThreads; i++ {
		go consumer(events, &consumers)
	}

	var producers sync.WaitGroup
	producers.Add(numThreads)
	for i := 0; i < numThreads; i++ {
		go producer(i, events, &producers)
	}

	// Close only after every producer has finished sending.
	producers.Wait()
	close(events)
	consumers.Wait()
}
