package worker

import (
	"context"
	"errors"
	"log"
	"sync"
	"taskflow-go/internal/apperrors"
	"taskflow-go/internal/config"
	"taskflow-go/internal/models"
	"taskflow-go/internal/queue"
)

// Actual worker code that picks job from queue and attempts to process
func Worker(ctx context.Context, workerID int, jobQueue queue.Queue, wg *sync.WaitGroup, cfg *config.Config) {

	// Listen for new job from jobs queue
	for {
		select {
		case <-ctx.Done():
			log.Printf("[Worker-%d] shutting down", workerID)
			return
		default:
			// exit if context cancelled
			if shouldStop(ctx, workerID) {
				return
			}

			// Pick job from queue if available
			job, err := jobQueue.Pop(ctx)
			if err != nil {
				// exit if context cancelled
				if shouldStop(ctx, workerID) {
					return
				}

				if errors.Is(err, apperrors.ErrQueueEmpty) {
					continue
				}

				log.Print(err.Error())
				continue
			}

			// Update status from "PENDING" to "RUNNING"
			job.Status = models.StatusRunning
			log.Printf("[Worker-%d] picked job %s", workerID, job.Name)

			// Wrapper for retrying processing job till maximum attempts allowed
			retry(ctx, cfg, job)

			// Log final job status and exit worker
			log.Printf("[Worker-%d] finished job %s, Status: %s", workerID, job.Name, job.Status)

			// Mark job processing complete (Succes/Failure doesn't matter)
			wg.Done()
		}
	}
}

// Check if context is cancelled
func shouldStop(ctx context.Context, workerID int) bool {
	if ctx.Err() != nil {
		log.Printf("[Worker-%d] shutting down", workerID)
		return true
	}
	return false
}
