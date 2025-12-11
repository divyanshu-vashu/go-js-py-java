package main

import (
	"encoding/json"
	"fmt"
	"log"
	"runtime"
	"strings"
	"sync/atomic" // Used for generating unique request IDs safely

	"github.com/valyala/fasthttp"
)

// --- GLOBAL WORKER POOL SETUP ---

// Job now includes a unique Request ID and a channel to send the result back to.
type Job struct {
	N          int
	RequestID  int64
	ResultChan chan<- Result // Each request will have its own channel
}

// Result also includes the Request ID for clarity.
type Result struct {
	N         int
	Fib       int
	Msg       string
	RequestID int64
}

// This is our single, global queue for all incoming jobs from all requests.
var JobsQueue chan Job

// A simple counter to give each incoming request a unique ID.
var requestCounter int64 = 0

// --- END GLOBAL SETUP ---

// The slow recursive function remains the same.
func fib(n int) int {
	if n <= 1 {
		return n
	}
	return fib(n-1) + fib(n-2)
}

// The worker function is now simpler. It just reads from the global JobsQueue.
// It doesn't need a WaitGroup. It runs forever.
func worker(id int, jobs <-chan Job) {
	for job := range jobs {
		// We use the new RequestID field in the log message.
		log.Printf("[Worker %d] [Req %d] Starting calculation for fib(%d)", id, job.RequestID, job.N)
		
		var resultPayload Result
		if job.N > 50 {
			log.Printf("[Worker %d] [Req %d] Skipping fib(%d) as it is too large", id, job.RequestID, job.N)
			resultPayload = Result{N: job.N, Fib: 0, Msg: "skipped (too large)", RequestID: job.RequestID}
		} else {
			result := fib(job.N)
			log.Printf("[Worker %d] [Req %d] Finished calculation for fib(%d)", id, job.RequestID, job.N)
			resultPayload = Result{N: job.N, Fib: result, RequestID: job.RequestID}
		}
		
		// Send the result back to the specific channel that the request handler is listening on.
		job.ResultChan <- resultPayload
	}
}

// countVowelsPerSentence remains the same.
func countVowelsPerSentence(paragraph string) []int {
	// ... (code is unchanged)
	sentences := strings.Split(paragraph, ".")
	vowelCounts := []int{}
	vowels := "aeiouAEIOU"
	for _, sentence := range sentences {
		if strings.TrimSpace(sentence) == "" {
			continue
		}
		count := 0
		for _, char := range sentence {
			if strings.ContainsRune(vowels, char) {
				count++
			}
		}
		vowelCounts = append(vowelCounts, count)
	}
	return vowelCounts
}

// --- Fasthttp Handlers ---

func requestHandler(ctx *fasthttp.RequestCtx) {
	switch string(ctx.Path()) {
	case "/":
		log.Println("Received GET request for /")
		fmt.Fprint(ctx, "Hello world")
	case "/count":
		countHandler(ctx)
	case "/fib":
		fibHandler(ctx)
	default:
		ctx.Error("Unsupported path", fasthttp.StatusNotFound)
	}
}

func countHandler(ctx *fasthttp.RequestCtx) {
	// ... (code is unchanged)
	log.Println("Received POST request for /count")
	if !ctx.IsPost() {
		ctx.Error("Only POST requests are allowed", fasthttp.StatusMethodNotAllowed)
		return
	}
	paragraph := string(ctx.PostBody())
	counts := countVowelsPerSentence(paragraph)
	ctx.SetContentType("application/json")
	json.NewEncoder(ctx).Encode(counts)
}


// The handler is now just a "producer". It creates jobs and puts them on the global queue.
func fibHandler(ctx *fasthttp.RequestCtx) {
	// Atomically increment the counter to get a unique ID for this request.
	reqID := atomic.AddInt64(&requestCounter, 1)

	log.Printf("[Req %d] Received POST request for /fib", reqID)
	if !ctx.IsPost() {
		ctx.Error("Only POST requests are allowed", fasthttp.StatusMethodNotAllowed)
		return
	}

	paragraph := string(ctx.PostBody())
	numbersToCalculate := countVowelsPerSentence(paragraph)
	log.Printf("[Req %d] Vowel counts to process: %v. Submitting to global queue...", reqID, numbersToCalculate)

	// Create a DEDICATED channel for this one request to get its results back.
	numJobs := len(numbersToCalculate)
	resultChan := make(chan Result, numJobs)

	// Submit all jobs to the GLOBAL queue.
	for _, n := range numbersToCalculate {
		JobsQueue <- Job{
			N:          n,
			RequestID:  reqID,
			ResultChan: resultChan, // Give the worker our specific return channel
		}
	}

	// Wait to receive exactly the number of results we expect for THIS request.
	finalResult := make(map[int]interface{})
	for i := 0; i < numJobs; i++ {
		result := <-resultChan
		if result.Msg != "" {
			finalResult[result.N] = result.Msg
		} else {
			finalResult[result.N] = result.Fib
		}
	}
	
	log.Printf("[Req %d] All tasks completed. Sending response.", reqID)
	ctx.SetContentType("application/json")
	json.NewEncoder(ctx).Encode(finalResult)
}

func main() {
	// Determine the number of workers.
	numWorkers := runtime.NumCPU()
	
	// Initialize our global jobs queue. A buffer of 1000 is plenty.
	JobsQueue = make(chan Job, 1000)

	// START THE GLOBAL WORKER POOL (ONCE!)
	fmt.Printf("Starting %d global workers...\n", numWorkers)
	for w := 1; w <= numWorkers; w++ {
		go worker(w, JobsQueue)
	}
	
	fmt.Println("Server with global worker pool starting on port 8000...")
	if err := fasthttp.ListenAndServe(":8000", requestHandler); err != nil {
		log.Fatalf("Error in ListenAndServe: %s", err)
	}
}