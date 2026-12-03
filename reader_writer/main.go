//main.go
//Copyright (C) 2026 Oliwier Jakubiec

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
// Author: Oliwier Jakubiec
// Created on 05/10/2026
//--------------------------------------------

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

var wg sync.WaitGroup

const readerCount = 5
const writerCount = 2
const loopCount = 3

// Reader function. Any reader can read (enter/leave) the text file.
func reader(readerNum int, wLock *sync.Mutex, rLock *sync.Mutex, counter *int, textFile *string) {

	for range loopCount {

		// Check if there is a writer waiting. Wait for the writer to prevent starvation
		wLock.Lock()
		wLock.Unlock()

		// Increment the readers count
		rLock.Lock()
		if *counter == 0 {
			// If this is the first reader, block any writers from entering
			wLock.Lock()
			*counter++
			rLock.Unlock()
		} else {
			*counter++
			rLock.Unlock()
		}

		// Critical Section
		fmt.Printf("Reader: %d reading textfile -> \"%s\"\n", readerNum, *textFile)

		// Decrement the reader counter as the reader leaves the text file
		rLock.Lock()
		*counter--
		if *counter == 0 {
			wLock.Unlock()
		}
		rLock.Unlock()

		// simulate work
		time.Sleep(time.Second * time.Duration(rand.Intn(5)))
	}
	fmt.Printf("Reader: %d exiting\n", readerNum)
	// notify waitgroup
	wg.Done()
}

// Writer function. Must wait for all Readers to leave the text file to enter.
func writer(writerNum int, wLock *sync.Mutex, textFile *string) {

	for range loopCount {
		fmt.Printf("Writer: %d waiting to enter textfile\n", writerNum)

		// Block writers from entering
		wLock.Lock()

		// Critical Section
		*textFile = fmt.Sprintf("Hello World! - modified by writer %d", writerNum)
		fmt.Printf("Writer: %d writing text file -> \"%s\"\n", writerNum, *textFile)

		// Unblock writers
		wLock.Unlock()

		// simulate other work
		time.Sleep(time.Second * time.Duration(rand.Intn(5)))
	}
	fmt.Printf("Writer: %d exiting\n", writerNum)
	wg.Done()
}

func main() {
	wg.Add(readerCount + writerCount)

	// Initialise
	textFile := "Hello World!"
	readersCounter := 0
	rLock := sync.Mutex{}
	wLock := sync.Mutex{}

	// Launch readers
	for i := range readerCount {
		go reader(i, &wLock, &rLock, &readersCounter, &textFile)
	}

	// Launch writers
	for i := range writerCount {
		go writer(i, &wLock, &textFile)
	}

	// wait for all threads
	wg.Wait()
}
