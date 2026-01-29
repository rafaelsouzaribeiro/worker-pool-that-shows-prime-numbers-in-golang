package main

import (
	"fmt"

	workerpool "github.com/rafaelsouzaribeiro/worker-pool-that-shows-prime-numbers-in-golang/internal/infra/worker-pool"
)

func main() {

	numbers := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}

	wm := workerpool.NewWorkerManager(3, len(numbers))

	wm.Start()

	go func() {
		wm.AddJobs(numbers)
		wm.Close()
	}()

	wm.ShowResults()

	fmt.Println("\n✅ Processamento concluído!")
}
