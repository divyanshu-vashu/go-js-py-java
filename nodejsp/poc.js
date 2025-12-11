import { performance } from 'perf_hooks';

function fib(n) {
  if (n <= 1) return n;
  return fib(n - 1) + fib(n - 2);
}

const testCases = [1, 10,25,37,43,46,48,50, 100];
const testCases2 = [1, 10, 100, 1000, 10000, 100000, 1000000, 10000000];

function runFib(n){

    return new Promise((resolve)=>{
        setImmediate(()=>{
        if (n> 50){
            console.log(`fib(${n}) is taking too long`);
            return resolve();
        }
        const start = performance.now();
        const result = fib(n);
        const end = performance.now();
        console.log(`fib(${n}) = ${result} in time taken ${end - start} ms`);
        resolve();
    });
    });
        
}

(async ()=>{
    console.log(`\nRunning fib...`);

    const p = testCases.map(n=>runFib(n));
    console.log(`\n${p}`);
    await Promise.all(p);

    console.log(`\nall task completed`);
})();
