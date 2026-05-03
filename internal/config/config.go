package config

import (
	"context"
	"time"
)

type Config struct {
	WorkerPool    int
	QueueCapacity int
	MaxRetries    int

	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	RedisQueueName string
	RedisProtocol  int
	RedisPopWait   time.Duration
}

func Default(ctx context.Context) *Config {
	return &Config{
		WorkerPool:     3,
		QueueCapacity:  10,
		MaxRetries:     5,
		RedisAddr:      "localhost:6379",
		RedisPassword:  "mypassword",
		RedisDB:        0,
		RedisQueueName: "jobs",
		RedisProtocol:  2,
		RedisPopWait:   5 * time.Second,
	}
}
