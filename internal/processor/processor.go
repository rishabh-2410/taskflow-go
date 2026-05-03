package processor

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"taskflow-go/internal/models"
)

// Simulate processing of job with randomized success and failure (50% failure)
// Will be removed later with real world processing
func Process(ctx context.Context, job *models.Job) error {

	// Get 0 or 1 randomly
	if rand.Intn(2) == 0 {
		return errors.New("Unable to process job")
	}

	log.Printf("Job-%d finished successfully", job.ID)
	return nil
}
