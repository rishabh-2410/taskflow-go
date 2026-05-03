package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"taskflow-go/internal/config"
	"taskflow-go/internal/models"
	"taskflow-go/internal/queue"
	"taskflow-go/internal/worker"
)

func main() {
	log.Print("Starting taskflow...")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Channel for manual os signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigCh
		log.Printf("received signal: %v, shutting down...", sig)
		cancel()
	}()

	// Initialize config
	cfg := config.Default(ctx)

	// Create a waitGroup to track and wait till all jobs are complete (Implements basic counter under the hood)
	var wg sync.WaitGroup
	log.Print("Initialized wait group")

	// // Create a channel that stores pointers to Job objects.
	// // This is used for simlating a queue.
	// jobQueue := NewInMemoryQueue(QueueCapacity)
	// log.Print("Initialized queue (channel) for jobs")

	jobQueue, err := queue.NewRedisQueue(ctx, cfg)
	if err != nil {
		log.Print(err.Error())
		return
	}

	// Start workers, all workers are active in the background and listen to the same channel.
	for i := 1; i <= cfg.WorkerPool; i++ {
		go worker.Worker(ctx, i, jobQueue, &wg, cfg)
	}

	// Create and send jobs to the channel
	for i := 0; i < cfg.QueueCapacity; i++ {
		wg.Add(1)
		job := &models.Job{
			ID:         i,
			Name:       fmt.Sprintf("job-%d", i),
			RetryCount: 0,
			Status:     models.StatusPending,
		}
		jobQueue.Push(ctx, job)
	}

	// Wait for all jobs to be processed
	wg.Wait()
	log.Print("All jobs completed")
}
