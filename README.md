# Language Performance Battle

This repository demonstrates a simple benchmark comparing **Go, Java, JavaScript (Node.js)**, and **Python** for the same workload: text parsing + CPU-heavy Fibonacci calculation + concurrency.

> **Purpose:** show how different languages and concurrency models behave when handling CPU-bound tasks and text-processing in a simple HTTP service.

---

## What the servers do (common behavior)

All language implementations expose the same API surface and accept plain-text POST bodies. The workflow:

1. Extract a number `N` from the input sentence (if present).
2. Count vowels in the sentence and append the counts to an array.
3. Compute the Fibonacci sequence from 0..N (bounded to 50 to avoid runaway work).
4. Return a JSON with the vowel counts, the requested `N`, and the computed Fibonacci result.

Each implementation uses the language-appropriate concurrency model:

* **Go:** goroutines
* **Java:** threads / thread pool
* **Node.js:** event loop + worker threads
* **Python:** ProcessPoolExecutor / multiprocessing

---

##  API Endpoints (identical across languages)

* `GET /` — health check
* `POST /count` — body: plain text; returns vowel counts
* `POST /fib` — body: plain text; extracts number and runs heavy Fibonacci calculation

### Example `curl` (replace `PORT` with language port)

```bash
# health
curl http://localhost:PORT/

# count
curl -X POST -H "Content-Type: text/plain" -d "This is a simple sentence." http://localhost:PORT/count

# fib
curl -X POST -H "Content-Type: text/plain" -d "Give me fib 40" http://localhost:PORT/fib
```

Default ports used during tests:

* Go (Fasthttp): `8080` (project example); test runner used `8000` in logs
* Node.js (Express): `3000` (project example); test runner used `8000` in logs
* Python (FastAPI/Uvicorn): `8000`
* Java (Spring Boot/Jetty): `9090` (project example); test runner used `8000` in logs

---

## Performance Results (Recorded runs)

> These are taken from the run logs (single-run snapshots). Each run used **Parallel Fibonacci** tests with **Concurrency = 100**.

| Language    |     Timestamp (IST) | Total Req | Successful | Failed | Total Test Time (s) | Avg Resp (ms) |    Avg (s) |     Min (ms) |     Max (ms) |  RPS |
| ----------- | ------------------: | --------: | ---------: | -----: | ------------------: | ------------: | ---------: | -----------: | -----------: | ---: |
| **Java**    | 2025-11-09 13:32:53 |       100 |        100 |      0 |            538.9440 |    275,529.03 |   275.53 s |    30,879.68 |   538,942.84 | 0.19 |
| **Go**      | 2025-11-09 13:18:53 |       100 |        100 |      0 |            694.6025 |    357,537.92 |   357.54 s |    42,145.38 |   694,601.71 | 0.14 |
| **Node.js** | 2025-11-09 18:02:25 |       100 |        100 |      0 |          3,072.8351 |  2,594,609.22 | 2,594.61 s |   171,564.44 | 3,072,834.44 | 0.03 |
| **Python**  | 2025-11-09 15:51:56 |       100 |         14 |     86 |          4,720.6931 |  3,047,133.64 | 3,047.13 s | 1,976,910.72 | 4,548,685.09 | 0.02 |

**Notes:**

* `Avg (s)` column is `Avg Resp (ms)` converted to seconds for readability.
* `RPS` (requests per second) is reported by the test runner.
* Python run had many server errors (HTTP 500) under concurrency — see observations.

---

## 🔍 Observations & Quick Analysis

1. **Java and Go performed best** overall in these recorded runs: they completed 100/100 requests and have far lower average latencies (seconds vs tens of minutes).
2. **Node.js** completed all requests but with much larger average latency compared to Go/Java. This is expected given heavy CPU-bound work and how Node.js offloads CPU work to worker threads; runtime/worker configuration affects results.
3. **Python** showed a high failure rate at concurrency level 100 (14 successful, 86 failed). The failures indicate the server ran into resource or concurrency limits (worker pool exhaustion, timeout, memory, or an unhandled exception under load).
4. **Min/Max spread**: Java and Go min latencies are an order of magnitude lower than Node/Python min latencies — indicating faster single-request handling for heavy CPU tasks.

---

##  Recommendations / Next steps

* **Stabilize Python under load**: increase worker pool, add graceful queueing, add request timeouts and exception handling, profile memory usage.
* **Tune Node.js worker pool**: experiment with number of worker threads and chunking of Fibonacci computation.
* **Repeat benchmarks** with identical machine settings and multiple runs to remove noise; record system metrics (CPU, memory, context switches) during tests.
* **Add graphs** (latency distribution, success/failure over time) to the repo for clearer comparison.

---

## Included Files

* `server_go/` — Go implementation
* `server_java/` — Java implementation
* `server_js/` — Node.js implementation
* `server_python/` — Python implementation
* `bench_runner/` — benchmarking scripts and runner logs

---

##  License

MIT — feel free to fork, improve, and run your own benchmarks.

---

If you want, I can also:

* Add a `benchmarks/` folder with CSV/JSON results and scripts to generate plots
* Create a short `results.md` with graphs and per-language tuning notes
* Add CI job to run smoke tests for `/` and `/count` on PRs

Tell me what you'd like next.
