package modules

import (
	"sync"
	"time"
)

func WorkerPool() []int {
	const MaxThread = 12
	const WorkCount = 500

	var numArr []int
	work := make(chan int)
	out := make(chan int)
	var wg sync.WaitGroup
	var recvWg sync.WaitGroup

	for i := 0; i < MaxThread; i++ {
		go Worker(i, work, out, &wg)
	}

	recvWg.Add(1)
	go func() {
		defer recvWg.Done()
		for res := range out {
			numArr = append(numArr, res)
		}
	}()

	for i := 0; i < WorkCount; i++ {
		wg.Add(1)
		work <- i
	}
	close(work)

	go func() {
		wg.Wait()
		close(out)
	}()

	recvWg.Wait()
	return numArr
}

func Worker(id int, work chan int, out chan int, wg *sync.WaitGroup) {
	for task := range work {
		time.Sleep(time.Second)
		out <- task
		wg.Done()
	}
}
