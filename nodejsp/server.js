// server.js
import express from 'express';
import { fileURLToPath } from 'url';
import path from 'path';
import os from 'os'; // We need this to get the number of CPU cores
import Piscina from 'piscina'; // Import the piscina library

const app = express();
const PORT = 8000;

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// --- THE WORKER POOL INITIALIZATION ---
// This is the most important change. We create the pool ONCE.
const piscina = new Piscina({
  // The path to the file that contains the work to be done.
  filename: path.resolve(__dirname, 'fib-worker-piscina.js'),
  // Set the min and max threads to the number of CPU cores on the machine.
  // This creates a FIXED-SIZE thread pool, exactly like the Java version.
  minThreads: os.cpus().length,
  maxThreads: os.cpus().length,
});

// Middleware to parse raw text bodies
app.use(express.text({ type: 'text/plain' }));

// --- Helper Function (Unchanged) ---
function countVowels(paragraph) {
  const sentences = paragraph.split('.').filter(s => s.trim().length > 0);
  const vowelCounts = [];
  const vowels = "aeiouAEIOU";

  for (const sentence of sentences) {
    let count = 0;
    for (const char of sentence) {
      if (vowels.includes(char)) {
        count++;
      }
    }
    vowelCounts.push(count);
  }
  return vowelCounts;
}

// --- Routes ---

// Route 1: "/" (Unchanged)
app.get('/', (req, res) => {
  res.send('Hello world');
});

// Route 2: "/count" (Unchanged)
app.post('/count', (req, res) => {
  const paragraph = req.body;
  if (!paragraph || typeof paragraph !== 'string') {
    return res.status(400).send('Please provide a paragraph in the request body.');
  }
  const counts = countVowels(paragraph);
  res.json(counts);
});

// Route 3: "/fib" - REWRITTEN TO USE THE WORKER POOL
app.post('/fib', (req, res) => {
  const paragraph = req.body;
  if (!paragraph || typeof paragraph !== 'string') {
    return res.status(400).send('Please provide a paragraph in the request body.');
  }

  const numbersToCalculate = countVowels(paragraph);
  console.log(`[Main] Vowel counts to process: ${numbersToCalculate}. Submitting to pool...`);

  const promises = numbersToCalculate.map(n => {
    if (n > 50) {
      console.log(`[Main] Skipping fib(${n}) as it's too large.`);
      // Return a resolved promise for the skipped value to keep the structure for Promise.all
      return Promise.resolve({ n, fib: 'skipped (too large)' });
    }
    
    // THE KEY CHANGE: Instead of "new Worker()", we run the task on the pool.
    // piscina.run(task, options) returns a promise with the result.
    return piscina.run(n)
      .then(result => ({ n, fib: result })); // We wrap the result to remember which 'n' it was for.
  });

  Promise.all(promises)
    .then(results => {
      console.log("[Main] All pool tasks finished. Sending response.");
      const finalResult = results.reduce((acc, val) => {
        acc[val.n] = val.fib;
        return acc;
      }, {});
      res.json(finalResult);
    })
    .catch(err => {
      console.error("[Main] An error occurred in the worker pool:", err);
      res.status(500).send('An error occurred during Fibonacci calculation.');
    });
});

app.listen(PORT, () => {
  console.log(`Express server with Piscina worker pool listening on http://localhost:${PORT}`);
  console.log(`Pool configured with ${os.cpus().length} threads.`);
});