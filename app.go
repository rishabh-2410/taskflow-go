package main

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"
)

// Single job model
type Job struct {
	ID         int
	Name       string
	RetryCount int
	Status     string
}

// Wrapper variables for status
const (
	StatusPending = "PENDING"
	StatusRunning = "RUNNING"
	StatusSuccess = "SUCCESS"
	StatusFailed  = "FAILED"
)

// Hard coded capacities
const (
	WorkerPool    = 3
	QueueCapacity = 10
	MaxRetries    = 5
)

// Simulate processing of job with randomized success and failure (50% failure)
// Will be removed later with real world processing
func process(job *Job) error {

	// Get 0 or 1 randomly
	if rand.Intn(2) == 0 {
		return errors.New("Unable to process job")
	}

	log.Printf("Job-%d finished successfully", job.ID)
	return nil
}

// Actual worker code that picks job from queue and attempts to process
func worker(workerID int, jobQueue <-chan *Job, wg *sync.WaitGroup) {

	// Listen for new job from jobs queue
	for job := range jobQueue {

		// Update status from "PENDING" to "RUNNING"
		job.Status = StatusRunning
		log.Printf("[Worker-%d] picked job %s", workerID, job.Name)

		// Loop for retry logic
		// Retries are capped with 'MaxRetries'
		for attempt := 1; attempt <= MaxRetries; attempt++ {

			// Update attempt number in job for job state tracking
			job.RetryCount = attempt

			// Process job
			err := process(job)

			// If no err, job processed successfully
			if err == nil {
				job.Status = StatusSuccess
				break
			}

			// If job failed and this iteration was the last attempt, log failure and exit loop
			if attempt == MaxRetries {
				log.Printf("Final attempt %d failed for Job-%d", attempt, job.ID)
				job.Status = StatusFailed
				break
			}

			// If job failed, but its not the last attempt, keep retrying after backoff.

			// Calculate exponential backoff (right shift bits to get 1,2,4,8 and so on)
			backoffDuration := 1 << (attempt - 1)
			log.Printf("[Attempt-%d] [Job-%d] failed: %v, backing off for %ds", job.RetryCount, job.ID, err, backoffDuration)
			time.Sleep(time.Duration(backoffDuration) * time.Second)
		}

		// Log final job status and exit worker
		log.Printf("[Worker-%d] finished job %s, Status: %s", workerID, job.Name, job.Status)

		// Mark job processing complete (Succes/Failure doesn't matter)
		wg.Done()
	}
}

func main() {
	log.Print("Starting taskflow...")

	// Create a waitGroup to track and wait till all jobs are complete (Implements basic counter under the hood)
	var wg sync.WaitGroup
	log.Print("Initialized wait group")

	// Create a channel that stores pointers to Job objects.
	// This is used for simlating a queue.
	jobQueue := make(chan *Job, QueueCapacity)
	log.Print("Initialized queue (channel) for jobs")

	// Start workers, all workers are active in the background and listen to the same channel.
	for i := 1; i <= WorkerPool; i++ {
		go worker(i, jobQueue, &wg)
	}

	// Create and send jobs to the channel
	for i := 0; i < QueueCapacity; i++ {
		wg.Add(1)
		job := &Job{
			ID:         i,
			Name:       fmt.Sprintf("job-%d", i),
			RetryCount: 0,
			Status:     StatusPending,
		}
		jobQueue <- job
	}

	// Once all jobs are pushed, close the channel.
	// Channel can only be closed by the sender
	// On a buffered channel, even if sender closes the channel, receiver can still read from
	// the channel, untill the channel is empty.
	close(jobQueue)

	// Wait for all jobs to be processed
	wg.Wait()
	log.Print("All jobs completed")
}
