package queue

import (
	"context"
	"encoding/json"
	"errors"
	"taskflow-go/internal/apperrors"
	"taskflow-go/internal/config"
	"taskflow-go/internal/models"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	redis *redis.Client
}

func NewRedisQueue(ctx context.Context, cfg *config.Config) (*RedisQueue, error) {
	// rdb is always non-nil
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword, // password set using --requirepass flag
		DB:       cfg.RedisDB,
		Protocol: cfg.RedisProtocol,
	})
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		return nil, err
	}
	return &RedisQueue{
		redis: rdb,
	}, nil
}

func (rq *RedisQueue) Push(ctx context.Context, job *models.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return rq.redis.LPush(ctx, "jobs", data).Err()
}

func (rq *RedisQueue) Pop(ctx context.Context) (*models.Job, error) {
	val, err := rq.redis.BRPop(ctx, 1*time.Second, "jobs").Result()
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		if errors.Is(err, redis.Nil) {
			return nil, apperrors.ErrQueueEmpty
		}
		return nil, err
	}
	data := val[1]
	var job models.Job
	err = json.Unmarshal([]byte(data), &job)
	if err != nil {
		return nil, err
	}

	return &job, nil

}
