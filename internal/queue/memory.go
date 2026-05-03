package queue

import (
	"errors"
	"taskflow-go/internal/models"
)

var ErrQueueClosed = errors.New("queue closed")

type InMemoryQueue struct {
	ch chan *models.Job
}

func NewInMemoryQueue(capacity int) *InMemoryQueue {
	ch := make(chan *models.Job, capacity)
	return &InMemoryQueue{
		ch: ch,
	}
}

func (imq *InMemoryQueue) Push(job *models.Job) error {
	imq.ch <- job
	return nil
}

func (imq *InMemoryQueue) Pop() (*models.Job, error) {
	job, ok := <-imq.ch
	if !ok {
		return nil, ErrQueueClosed
	}
	return job, nil
}

func (imq *InMemoryQueue) Close() {
	close(imq.ch)
}
