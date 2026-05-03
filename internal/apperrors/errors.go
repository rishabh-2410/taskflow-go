package apperrors

import "errors"

const (
	QueueEmpty  = "queue empty"
	QueueClosed = "queue closed"
)

var (
	ErrQueueClosed = errors.New(QueueClosed)
	ErrQueueEmpty  = errors.New(QueueEmpty)
)
