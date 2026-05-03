package worker

import (
	"context"
	"log"
	"taskflow-go/internal/config"
	"taskflow-go/internal/models"
	"taskflow-go/internal/processor"
	"time"
)

// Retries processing job till its out of attempts
func retry(ctx context.Context, cfg *config.Config, job *models.Job) {

	// Loop for retry logic
	// Retries are capped with 'MaxRetries'
	for attempt := 1; attempt <= cfg.MaxRetries; attempt++ {

		// Update attempt number in job for job state tracking
		job.RetryCount = attempt

		// Process job
		err := processor.Process(ctx, job)

		// If no err, job processed successfully
		if err == nil {
			job.Status = models.StatusSuccess
			break
		}

		// If job failed and this iteration was the last attempt, log failure and exit loop
		if attempt == cfg.MaxRetries {
			log.Printf("Final attempt %d failed for Job-%d", attempt, job.ID)
			job.Status = models.StatusFailed
			break
		}

		// If job failed, but its not the last attempt, keep retrying after backoff
		backoffInterval := calculateBackoffInterval(attempt)
		log.Printf("[Attempt-%d] [Job-%d] failed: %v, backing off for %ds", job.RetryCount, job.ID, err, int(backoffInterval.Seconds()))
		time.Sleep(backoffInterval)
	}
}

// Calculate exponential backoff interval
func calculateBackoffInterval(attempt int) time.Duration {
	backoffDuration := 1 << (attempt - 1)
	return time.Duration(backoffDuration) * time.Second
}
