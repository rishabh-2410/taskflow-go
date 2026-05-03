package queue

import (
	"context"
	"taskflow-go/internal/models"
)

type Queue interface {
	Push(context.Context, *models.Job) error
	Pop(context.Context) (*models.Job, error)
}
