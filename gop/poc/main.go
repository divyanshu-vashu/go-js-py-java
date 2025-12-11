package main

import (
	"fmt"
	"sync"
	"time"
)

func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}


func runFib(n int, wg *sync.WaitGroup) (int, error) {
	defer wg.Done()

	if n > 50 {
		fmt.Printf("fib(%d) is taking too long\n", n)
		return 0, nil
	}

	start := time.Now()
	result := fib(n)
	elapsed := time.Since(start)

	fmt.Printf("fib(%d) = %d in time taken %.4f ms\n", n, result, float64(elapsed.Microseconds())/1000)
	return result, nil

}

func runnerPoc(testCases []int) map[int]int {
	fmt.Println("Running Fibonacci tasks using goroutines...\n");

	var wg sync.WaitGroup
	results := make(map[int]int)
	for _, n := range testCases {
		wg.Add(1)
		result, err := runFib(n, &wg)
		if err != nil {
			fmt.Printf("Error running fib(%d): %v\n", n, err)
			continue
		}
		results[n] = result
	}

	wg.Wait()
	fmt.Println("\n✅ All tasks completed.")
	return results
}

func main() {
	runnerPoc([]int{1, 10, 25, 37, 43, 46, 48, 50, 100})
}

