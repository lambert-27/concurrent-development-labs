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
