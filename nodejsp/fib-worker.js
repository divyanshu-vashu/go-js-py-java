// fib-worker.js
import { parentPort } from 'worker_threads';

// The computationally expensive, blocking function
function fib(n) {
  if (n <= 1) return n;
  return fib(n - 1) + fib(n - 2);
}

// Listen for messages from the main thread
parentPort.on('message', (n) => {
  console.log(`[Worker] Received task to calculate fib(${n})`);
  const result = fib(n);
  // Post the result back to the main thread
  parentPort.postMessage({ n: n, fib: result });
});