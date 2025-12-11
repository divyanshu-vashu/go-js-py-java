// server.js
import express from 'express';
import { Worker } from 'worker_threads';
import { fileURLToPath } from 'url';
import path from 'path';

const app = express();
const PORT = 8000;

// This is needed to correctly resolve the path to our worker file in ES Modules
const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);

// Middleware to parse raw text bodies
app.use(express.text({ type: 'text/plain' }));

// --- Helper Function ---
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

// Route 1: "/" - Simple hello world
app.get('/', (req, res) => {
  res.send('Hello world');
});

// Route 2: "/count" - Counts vowels and returns an array
app.post('/count', (req, res) => {
  const paragraph = req.body;
  if (!paragraph || typeof paragraph !== 'string') {
    return res.status(400).send('Please provide a paragraph in the request body.');
  }
  const counts = countVowels(paragraph);
  res.json(counts);
});

// Route 3: "/fib" - Uses worker threads to calculate Fibonacci
app.post('/fib', (req, res) => {
  const paragraph = req.body;
  if (!paragraph || typeof paragraph !== 'string') {
    return res.status(400).send('Please provide a paragraph in the request body.');
  }

  const numbersToCalculate = countVowels(paragraph);
  console.log(`[Main] Received paragraph. Vowel counts to process: ${numbersToCalculate}`);

  const promises = numbersToCalculate.map(n => {
    return new Promise((resolve, reject) => {
      // Don't create workers for numbers that will take an extreme amount of time
      if (n > 50) {
        console.log(`[Main] Skipping fib(${n}) as it's too large for a timely response.`);
        return resolve({ n, fib: 'skipped (too large)' });
      }

      // Create a new worker for each number
      const worker = new Worker(path.resolve(__dirname, 'fib-worker.js'));

      // Listen for messages from the worker
      worker.on('message', resolve);
      worker.on('error', reject);
      worker.on('exit', (code) => {
        if (code !== 0) {
          reject(new Error(`Worker stopped with exit code ${code}`));
        }
      });
      
      // Send the number to the worker to start the calculation
      worker.postMessage(n);
    });
  });

  Promise.all(promises)
    .then(results => {
      console.log("[Main] All workers finished. Sending response.");
      // Convert array of {n, fib} objects to a single result object
      const finalResult = results.reduce((acc, val) => {
        acc[val.n] = val.fib;
        return acc;
      }, {});
      res.json(finalResult);
    })
    .catch(err => {
      console.error("[Main] An error occurred in a worker:", err);
      res.status(500).send('An error occurred during Fibonacci calculation.');
    });
});


app.listen(PORT, () => {
  console.log(`Express server listening on http://localhost:${PORT}`);
  console.log('Main event loop is now ready to handle requests...');
});