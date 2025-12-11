Of course. Here are the `curl` commands to test all three routes.

### The Most Important Point: `curl` is Language-Independent

Yes, the `curl` commands for testing are **exactly the same** regardless of whether your server is written in Go, Node.js, or Python.

`curl` is a command-line tool that sends HTTP requests to a URL. It has no idea what language the server is written in. All it cares about is the server's address (like `http://localhost:8000`) and the details of the HTTP request (the method like GET/POST, headers, and body).

The only thing that will change in the commands below is the **port number**, because each framework defaults to a different port:

* **Go (Fasthttp):** Port `8080` (as defined in our code)
* **Node.js (Express):** Port `3000`
* **Python (FastAPI/Uvicorn):** Port `8000`

---

### Universal `curl` Commands (Just Change the Port)

Here are the templates. Simply replace `PORT` with `8080`, `3000`, or `8000` depending on which server you are running.

#### Route 1:  `/` (GET request)

This route is the simplest. It just checks if the server is running.

```bash
curl http://localhost:PORT/
```

#### Route 2: `/count` (POST request with a text body)

This route sends a paragraph of text in the request body.

```bash
curl -X POST -H "Content-Type: text/plain" -d "This is a simple sentence. This one is a bit longer." http://localhost:PORT/count
```

* `-X POST`: Specifies the HTTP method as POST.
* `-H "Content-Type: text/plain"`: Sets the header to tell the server we are sending plain text.
* `-d "..."`: Defines the data (the body) of the request.

#### Route 3: `/fib` (POST request with a text body)

This command is structurally identical to the `/count` command, but it hits the `/fib` endpoint to trigger the heavy concurrent calculations.

```bash
curl -X POST -H "Content-Type: text/plain" -d "Concurrency is key. This sentence has many vowels for a big fib number." http://localhost:PORT/fib
```

---

### Language-Specific Examples (Commands Filled In)

Here are the specific commands you can copy and paste for each of your servers.

### 1. For the Go (Fasthttp) Server

* **Default Port:** `8080`

```bash
# Test root route
curl http://localhost:8080/

# Test vowel counting
curl -X POST -H "Content-Type: text/plain" -d "This is a simple sentence. This one is a bit longer." http://localhost:8080/count

# Test concurrent Fibonacci calculation
curl -X POST -H "Content-Type: text/plain" -d "Concurrency is key. This sentence has many vowels for a big fib number." http://localhost:8080/fib
```

### 2. For the Node.js (Express) Server

* **Default Port:** `3000`

```bash
# Test root route
curl http://localhost:3000/

# Test vowel counting
curl -X POST -H "Content-Type: text/plain" -d "This is a simple sentence. This one is a bit longer." http://localhost:3000/count

# Test concurrent Fibonacci calculation (using worker_threads)
curl -X POST -H "Content-Type: text/plain" -d "Concurrency is key. This sentence has many vowels for a big fib number." http://localhost:3000/fib
```

### 3. For the Python (FastAPI) Server

* **Default Port:** `8000`

```bash
# Test root route
curl http://localhost:8000/

# Test vowel counting
curl -X POST -H "Content-Type: text/plain" -d "This is a simple sentence. This one is a bit longer." http://localhost:8000/count

# Test concurrent Fibonacci calculation (using ProcessPoolExecutor)
curl -X POST -H "Content-Type: text/plain" -d "Concurrency is key. This sentence has many vowels for a big fib number." http://localhost:8000/fib
```
