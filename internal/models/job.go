package models

// Single job model
type Job struct {
	ID         int
	Name       string
	RetryCount int
	Status     Status
}
