package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	// "sync/atomic"
	"text/template"
	"time"
)

// inputText is the large payload for our POST requests.
const inputText = `Rust began as a personal project by Mozilla employee Graydon Hoare in 2006, who started the project due to his frustration with a broken elevator in his apartment building. Hoare named Rust after the group of fungi that is "over-engineered for survival". During the time period between 2006 and 2009, Rust was not publicized to others at Mozilla and was written in Hoare's free time;Hoare began speaking about the language around 2009 after a small group at Mozilla became interested in the project.Hoare cited languages from the 1970s, 1980s, and 1990s as influences — including CLU, BETA, Mesa, NIL, Erlang, Newsqueak, Napier, Hermes, Sather, Alef, and Limbo. He described the language as "technology from the past come to save the future from itself.":Early Rust developer Manish Goregaokar similarly described Rust as being based on "mostly decades-old research.by aeiouaeiouaeiouaeiouaeiouaeiouaeiouaeiouaeiouaaaa`

// TestResult holds the outcome of a single HTTP request.
type TestResult struct {
	Duration   time.Duration
	StatusCode int
	Err        error
}

// SummaryReport holds the aggregated results of a test suite.
type SummaryReport struct {
	TestType           string
	Concurrency        int
	Timestamp          string
	TotalRequests      int
	SuccessfulRequests int64
	FailedRequests     int64
	TotalDuration      float64
	AvgTime            float64
	MinTime            float64
	MaxTime            float64
	RPS                float64
}

const summaryTemplate = `
=====================================================
          Performance Test Summary
=====================================================
Test Type:         {{.TestType}}
{{if .Concurrency}}Concurrency Level: {{.Concurrency}}{{end}}
Timestamp:         {{.Timestamp}}
-----------------------------------------------------
Total Requests:    {{.TotalRequests}}
Successful:        {{.SuccessfulRequests}}
Failed:            {{.FailedRequests}}
Total Test Time:   {{.TotalDuration | printf "%.4f"}}s
-----------------------------------------------------
Response Times:
  Average:         {{.AvgTime | printf "%.4f"}}ms
  Min:             {{.MinTime | printf "%.4f"}}ms
  Max:             {{.MaxTime | printf "%.4f"}}ms
  RPS (Req/Sec):   {{.RPS | printf "%.2f"}}
=====================================================
`

func main() {
	// ====================================================================
	//                       --- CONFIGURATION ---
	// ====================================================================

	const testLang = "js"
	const mode = "max" // "normal" or "max"
	
	const port = 8000
	const parallelLevels = 100
	const outputDir = "/Users/vashusingh/Documents/Coding/project/blog/test"
	const host = "http://localhost"
	
	// ====================================================================
	//                    --- END OF CONFIGURATION ---
	// ====================================================================

	// --- Setup Logging ---
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("FATAL: Could not create output directory: %v", err)
	}
	timestamp := time.Now().Format("2006-01-02_15-04-05.000")
	fileName := filepath.Join(outputDir, fmt.Sprintf("%s_%s_%d_%s.log", testLang, mode, parallelLevels, timestamp))
	file, err := os.Create(fileName)
	if err != nil {
		log.Fatalf("FATAL: Could not create log file: %v", err)
	}
	defer file.Close()

	multiWriter := io.MultiWriter(os.Stdout, file)
	logger := log.New(multiWriter, "", log.LstdFlags)
	logger.Printf("Starting performance test. Log file: %s\n", fileName)
	logger.Printf("Configuration: mode=%s, port=%d, parallelLevels=%v", mode, port, parallelLevels)

	targetBaseURL := fmt.Sprintf("%s:%d", host, port)

	// --- Run Test Suites Based on Mode ---
	// The sequential suite runs in ALL modes as a baseline.
	runSequentialSuite(logger, targetBaseURL)

	if mode == "max" {
		runParallelFibTest(logger, targetBaseURL, parallelLevels)
	} else if mode != "normal" {
		logger.Fatalf("Invalid mode specified: '%s'. Use 'normal' or 'max'.", mode)
	}

	logger.Println("\n✅ All tests completed.")
}

// runSingleRequest is a generic helper to perform one HTTP request and log its result.
func runSingleRequest(logger *log.Logger, testName, method, url, body string) {
	logger.Printf("\n--- Running %s ---\n", testName)

	var reqBody io.Reader
	if body != "" {
		reqBody = bytes.NewBufferString(body)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		logger.Printf("[FAIL] Could not create request for %s: %v", testName, err)
		return
	}
	if method == "POST" {
		req.Header.Set("Content-Type", "text/plain")
	}

	start := time.Now()
	resp, err := http.DefaultClient.Do(req)
	duration := time.Since(start)

	if err != nil {
		logger.Printf("[FAIL] Request for %s | Time: %s | Error: %v", testName, duration, err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		logger.Printf("[PASS] Request for %s | Status: %d | Time: %s", testName, resp.StatusCode, duration)
	} else {
		logger.Printf("[FAIL] Request for %s | Status: %d | Time: %s", testName, resp.StatusCode, duration)
	}
}

// runSequentialSuite runs one test against each of the three endpoints in order.
func runSequentialSuite(logger *log.Logger, baseURL string) {
	logger.Println("\n=====================================================")
	logger.Println("          Running Sequential Baseline Suite")
	logger.Println("=====================================================")
	runSingleRequest(logger, "Basic Root Test (/)", "GET", baseURL+"/", "")
	runSingleRequest(logger, "Basic Count Test (/count)", "POST", baseURL+"/count", inputText)
	runSingleRequest(logger, "Basic Fib Test (/fib)", "POST", baseURL+"/fib", inputText)
}

// runParallelFibTest runs N requests concurrently against the /fib endpoint.
func runParallelFibTest(logger *log.Logger, baseURL string, parallelCount int) {
	logger.Printf("\n=====================================================")
	logger.Printf("       Running Parallel Fibonacci Test (Concurrency: %d)", parallelCount)
	logger.Println("\n=====================================================")

	targetURL := baseURL + "/fib"
	var wg sync.WaitGroup
	resultsChan := make(chan TestResult, parallelCount)

	testStart := time.Now()

	for i := 0; i < parallelCount; i++ {
		wg.Add(1)
		go func(reqNum int) {
			defer wg.Done()
			bodyReader := bytes.NewReader([]byte(inputText))
			req, _ := http.NewRequest("POST", targetURL, bodyReader)
			req.Header.Set("Content-Type", "text/plain")

			reqStart := time.Now()
			resp, err := http.DefaultClient.Do(req)
			duration := time.Since(reqStart)

			result := TestResult{Duration: duration}
			if err != nil {
				result.Err = err
				logger.Printf("[FAIL] Request %d | Time: %s | Error: %v", reqNum+1, duration, err)
			} else {
				result.StatusCode = resp.StatusCode
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					logger.Printf("[PASS] Request %d | Status: %d | Time: %s", reqNum+1, resp.StatusCode, duration)
				} else {
					logger.Printf("[FAIL] Request %d | Status: %d | Time: %s", reqNum+1, resp.StatusCode, duration)
				}
				io.Copy(io.Discard, resp.Body)
				resp.Body.Close()
			}
			resultsChan <- result
		}(i)
	}

	wg.Wait()
	close(resultsChan)
	testDuration := time.Since(testStart)

	var allResults []TestResult
	for result := range resultsChan {
		allResults = append(allResults, result)
	}

	printSummary(logger, "Parallel Fibonacci", parallelCount, testDuration, allResults)
}

// printSummary calculates and prints the final report for a test suite.
func printSummary(logger *log.Logger, testType string, concurrency int, totalDuration time.Duration, results []TestResult) {
	// ... (This function remains unchanged)
	var totalReqTime time.Duration
	minTime := time.Duration(math.MaxInt64)
	maxTime := time.Duration(0)
	var successful, failed int64

	for _, r := range results {
		if r.Err == nil && r.StatusCode >= 200 && r.StatusCode < 300 {
			successful++
			totalReqTime += r.Duration
			if r.Duration < minTime {
				minTime = r.Duration
			}
			if r.Duration > maxTime {
				maxTime = r.Duration
			}
		} else {
			failed++
		}
	}

	avgTimeMs := 0.0
	if successful > 0 {
		avgTimeMs = float64(totalReqTime.Microseconds()) / 1000.0 / float64(successful)
	}
	
	rps := float64(len(results)) / totalDuration.Seconds()

	report := SummaryReport{
		TestType:           testType,
		Concurrency:        concurrency,
		Timestamp:          time.Now().Format(time.RFC1123),
		TotalRequests:      len(results),
		SuccessfulRequests: successful,
		FailedRequests:     failed,
		TotalDuration:      totalDuration.Seconds(),
		AvgTime:            avgTimeMs,
		MinTime:            float64(minTime.Microseconds()) / 1000.0,
		MaxTime:            float64(maxTime.Microseconds()) / 1000.0,
		RPS:                rps,
	}

	tmpl, err := template.New("summary").Parse(summaryTemplate)
	if err != nil {
		logger.Printf("Error creating summary template: %v", err)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, report); err != nil {
		logger.Printf("Error executing summary template: %v", err)
		return
	}
	logger.Println(buf.String())
}