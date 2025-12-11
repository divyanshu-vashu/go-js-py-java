package com.example.speed;

import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;
import java.util.Map;
import java.util.concurrent.ExecutorService;

@RestController
public class SpeedController {

    private final FibonacciService fibonacciService;
    private final ExecutorService taskExecutor;

    // Spring injects the service and executor bean automatically
    @Autowired
    public SpeedController(FibonacciService fibonacciService, ExecutorService taskExecutor) {
        this.fibonacciService = fibonacciService;
        this.taskExecutor = taskExecutor;
    }

    @GetMapping("/")
    public String index() {
        return "Hello World";
    }

    @PostMapping(value = "/count", consumes = "text/plain", produces = "application/json")
    public List<Integer> countVowels(@RequestBody String paragraph) {
        return fibonacciService.countVowels(paragraph);
    }

    @PostMapping(value = "/fib", consumes = "text/plain", produces = "application/json")
    public Map<String, Object> fibonacci(@RequestBody String paragraph) {
        // 1. Get the numbers from the paragraph
        List<Integer> numbers = fibonacciService.countVowels(paragraph);

        System.out.printf("[Request Thread %d] Received numbers for fib: %s. Offloading to executor...%n",
                Thread.currentThread().getId(), numbers);

        // 2. Pass the numbers and the executor to the service to run them concurrently
        Map<String, Object> results = fibonacciService.calculateFibConcurrently(numbers, taskExecutor);

        System.out.printf("[Request Thread %d] All tasks completed. Sending response.%n", Thread.currentThread().getId());
        return results;
    }
}