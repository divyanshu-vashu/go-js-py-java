package com.example.speed;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.context.annotation.Bean;
import org.springframework.scheduling.annotation.EnableAsync;

import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

@SpringBootApplication
public class SpeedApplication {

    public static void main(String[] args) {
        SpringApplication.run(SpeedApplication.class, args);
    }

    @Bean(destroyMethod = "shutdown")
    public ExecutorService taskExecutor() {
        // Creates a thread pool that reuses a fixed number of threads
        // operating off a shared unbounded queue.
        // We use the number of available processors to size the pool optimally.
        return Executors.newFixedThreadPool(Runtime.getRuntime().availableProcessors());
    }
}