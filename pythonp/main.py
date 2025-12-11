# main.py
import asyncio
import re
from concurrent.futures import ProcessPoolExecutor
from typing import List, Dict

from fastapi import FastAPI, Request, HTTPException
from fastapi.responses import JSONResponse


def fib(n: int) -> int:
    """Naive, blocking, recursive Fibonacci function."""
    if n <= 1:
        return n
    return fib(n - 1) + fib(n - 2)

def run_fib_task(n: int) -> tuple[int, int | str]:
    """
    A wrapper function to run in a separate process.
    It handles the calculation and includes a safety check.
    """
    # Safety check: recursive fib is extremely slow for n > ~40
    if n > 50:
        print(f"[Process] Skipping fib({n}): too large for this implementation.")
        return n, "skipped (too large)"
    
    print(f"[Process] Starting calculation for fib({n})...")
    result = fib(n)
    print(f"[Process] Finished calculation for fib({n}).")
    return n, result


# --- Helper Function ---
def count_vowels(paragraph: str) -> List[int]:
    """Takes a paragraph and returns an array of vowel counts for each sentence."""
    # Split sentences based on periods, question marks, or exclamation points
    sentences = re.split(r'[.?!]', paragraph)
    vowel_counts = []
    vowels = "aeiouAEIOU"

    for sentence in sentences:
        trimmed_sentence = sentence.strip()
        if trimmed_sentence:
            count = sum(1 for char in trimmed_sentence if char in vowels)
            vowel_counts.append(count)
            
    return vowel_counts


# --- FastAPI Application ---
app = FastAPI()
process_pool = ProcessPoolExecutor()


@app.on_event("shutdown")
def shutdown_event():
    """Ensure the process pool is shut down gracefully on app exit."""
    process_pool.shutdown()

# --- Routes ---

@app.get("/")
async def route_root():
    """Simple health check / hello world route."""
    return {"message": "Hello World"}


@app.post("/count", response_model=List[int])
async def route_count_vowels(request: Request):
    """
    Takes a plain text paragraph and returns a JSON array
    with the vowel count for each sentence.
    """
    try:
        paragraph = (await request.body()).decode()
        if not paragraph:
            raise HTTPException(status_code=400, detail="Request body cannot be empty.")
        
        counts = count_vowels(paragraph)
        return counts
    except Exception:
        raise HTTPException(status_code=400, detail="Invalid request body. Please send plain text.")


@app.post("/fib", response_model=Dict[str, int | str])
async def route_fibonacci(request: Request):
    """
    Takes a plain text paragraph, counts vowels per sentence,
    and then calculates the Fibonacci number for each count concurrently
    using a process pool.
    """
    paragraph = (await request.body()).decode()
    if not paragraph:
        raise HTTPException(status_code=400, detail="Request body cannot be empty.")
        
    numbers_to_calculate = count_vowels(paragraph)
    
    if not numbers_to_calculate:
        return {"message": "No sentences found to process."}

    print(f"[Request] Received numbers for fib calculation: {numbers_to_calculate}")

    loop = asyncio.get_running_loop()

    tasks = [
        loop.run_in_executor(process_pool, run_fib_task, n) 
        for n in numbers_to_calculate
    ]

    # asyncio.gather waits for all the background tasks to complete.
    results = await asyncio.gather(*tasks)
    # =================================================================

    # Convert the list of tuples [(n, res), ...] into a dictionary
    final_result = {str(n): res for n, res in results}
    
    print(f"[Request] Sending final result: {final_result}")
    return JSONResponse(content=final_result)


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)