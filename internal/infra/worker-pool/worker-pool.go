package workerpool

import (
	"context"
	"fmt"
	"sync"
)

type WorkerManager struct {
	cancel    context.CancelFunc
	ctx       context.Context
	waitGroup sync.WaitGroup
	jobs      chan int
	results   chan string
	workers   int
}

func NewWorkerManager(workers, jobs int) *WorkerManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &WorkerManager{
		cancel:  cancel,
		ctx:     ctx,
		jobs:    make(chan int, jobs),
		results: make(chan string, jobs),
		workers: workers,
	}
}

func (wm *WorkerManager) Start() {
	for i := 1; i <= wm.workers; i++ {
		wm.waitGroup.Add(1)
		go wm.worker(i)
	}

}

func (wm *WorkerManager) ShowResults() {
	for res := range wm.results {
		println(res)
	}
}

func (wm *WorkerManager) Close() {
	close(wm.jobs)
	wm.waitGroup.Wait()
	close(wm.results)
}

func (wm *WorkerManager) worker(id int) {
	defer wm.waitGroup.Done()

	for item := range wm.jobs {
		fmt.Printf("Worker %d processando job %d\n", id, item)
		wm.results <- fmt.Sprintf("Número %d é primo: %v\n", item, wm.isPrime(item))
	}

}

func (wm *WorkerManager) Shutdown() {
	wm.cancel()
	close(wm.jobs)
	wm.waitGroup.Wait()
	close(wm.results)
}

func (wm *WorkerManager) isPrime(n int) bool {
	if n <= 1 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func (wm *WorkerManager) AddJobs(jobs []int) {
	for _, job := range jobs {
		wm.jobs <- job
	}
}
