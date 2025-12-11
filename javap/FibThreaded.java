import java.util.*;
import java.util.concurrent.*;

public class FibThreaded {

    // Naive recursive Fibonacci
    public static long fib(int n) {
        if (n <= 1) return n;
        return fib(n - 1) + fib(n - 2);
    }

    // Thread task
    public static Callable<Void> runFib(int n) {
        return () -> {
            if (n > 50) {
                System.out.println("fib(" + n + ") is taking too long");
                return null;
            }

            long start = System.nanoTime();
            long result = fib(n);
            long end = System.nanoTime();

            double ms = (end - start) / 1_000_000.0;
            System.out.printf("fib(%d) = %d in time taken %.4f ms%n", n, result, ms);
            return null;
        };
    }

    public static void main(String[] args) throws InterruptedException {
        int[] testCases = {1, 10, 25, 37, 43, 46, 48, 50, 100};

        System.out.println("\nRunning Fibonacci tasks using threads...\n");

        ExecutorService executor = Executors.newFixedThreadPool(Runtime.getRuntime().availableProcessors());

        List<Future<Void>> futures = new ArrayList<>();

        for (int n : testCases) {
            futures.add(executor.submit(runFib(n)));
        }

        for (Future<Void> f : futures) {
            try {
                f.get(); 
            } catch (ExecutionException e) {
                e.printStackTrace();
            }
        }

        executor.shutdown();

        System.out.println("\n✅ All tasks completed.");
    }
}
