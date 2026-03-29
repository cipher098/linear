package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// Client implements port.JobQueue using Asynq.
type Client struct {
	client *asynq.Client
}

// New creates a new Asynq job queue client.
func New(redisOpt asynq.RedisClientOpt) *Client {
	return &Client{client: asynq.NewClient(redisOpt)}
}

// Enqueue enqueues a task immediately.
func (c *Client) Enqueue(ctx context.Context, taskType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("queue: marshal payload: %w", err)
	}
	task := asynq.NewTask(taskType, data)
	_, err = c.client.EnqueueContext(ctx, task)
	return err
}

// EnqueueIn enqueues a task after a delay.
func (c *Client) EnqueueIn(ctx context.Context, taskType string, delay time.Duration, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("queue: marshal payload: %w", err)
	}
	task := asynq.NewTask(taskType, data)
	_, err = c.client.EnqueueContext(ctx, task, asynq.ProcessIn(delay))
	return err
}
