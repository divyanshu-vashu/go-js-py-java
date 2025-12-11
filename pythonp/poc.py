from concurrent.futures import ThreadPoolExecutor, as_completed
import time
import os

# Naive recursive Fibonacci
def fib(n: int) -> int:
    if n <= 1:
        return n
    return fib(n - 1) + fib(n - 2)


def run_fib(n: int):
    if n > 50:
        print(f"fib({n}) is taking too long")
        return

    start = time.perf_counter()
    result = fib(n)
    end = time.perf_counter()

    ms = (end - start) * 1000
    print(f"fib({n}) = {result} in time taken {ms:.4f} ms")


def main():
    test_cases = [1, 10, 25, 37, 43, 46, 48, 50, 100]
    print("\nRunning Fibonacci tasks using threads...\n")

    # Use all available CPU cores
    max_workers = os.cpu_count() or 4
    with ThreadPoolExecutor(max_workers=max_workers) as executor:
        futures = [executor.submit(run_fib, n) for n in test_cases]

        # Wait for all threads to complete
        for f in as_completed(futures):
            try:
                f.result()
            except Exception as e:
                print(f"Error: {e}")

    print("\n✅ All tasks completed.")


if __name__ == "__main__":
    main()
