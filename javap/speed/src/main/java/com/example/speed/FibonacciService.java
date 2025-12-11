package com.example.speed;

import org.springframework.stereotype.Service;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Future;
import java.util.stream.Collectors;

@Service
public class FibonacciService {

    // Naive, CPU-bound recursive Fibonacci function
    public long fib(int n) {
        if (n <= 1) return n;
        return fib(n - 1) + fib(n - 2);
    }

    public List<Integer> countVowels(String paragraph) {
        List<Integer> vowelCounts = new ArrayList<>();
        String vowels = "aeiouAEIOU";

        // Split by period, question mark, or exclamation point
        String[] sentences = paragraph.split("[.?!]");

        for (String sentence : sentences) {
            String trimmedSentence = sentence.trim();
            if (!trimmedSentence.isEmpty()) {
                long count = trimmedSentence.chars()
                        .filter(c -> vowels.indexOf(c) != -1)
                        .count();
                vowelCounts.add((int) count);
            }
        }
        return vowelCounts;
    }

    public Map<String, Object> calculateFibConcurrently(List<Integer> numbers, ExecutorService executor) {
        // Create a list of tasks to be executed.
        // Each task will calculate one Fibonacci number.
        List<Callable<Map.Entry<Integer, Object>>> tasks = new ArrayList<>();

        for (int n : numbers) {
            tasks.add(() -> {
                System.out.printf("[Thread %d] Starting fib(%d)...%n", Thread.currentThread().getId(), n);
                // Safety check for very large numbers that would take too long
                if (n > 50) {
                    System.out.printf("[Thread %d] Skipping fib(%d) as it is too large.%n", Thread.currentThread().getId(), n);
                    return Map.entry(n, "skipped (too large)");
                }
                long result = fib(n);
                System.out.printf("[Thread %d] Finished fib(%d).%n , the value is %d", Thread.currentThread().getId(), n, result);
                return Map.entry(n, result);
            });
        }

        Map<String, Object> finalResults = new HashMap<>();
        try {
            // This is a blocking call. The request thread will wait here until
            // all submitted tasks in the list have completed.
            List<Future<Map.Entry<Integer, Object>>> futures = executor.invokeAll(tasks);

            // Process the results from the Future objects
            for (Future<Map.Entry<Integer, Object>> future : futures) {
                Map.Entry<Integer, Object> resultEntry = future.get();
                finalResults.put(String.valueOf(resultEntry.getKey()), resultEntry.getValue());
            }
        } catch (Exception e) {
            // In a real app, handle this exception more gracefully
            e.printStackTrace();
            Thread.currentThread().interrupt(); // Restore the interrupted status
        }
        return finalResults;
    }
}