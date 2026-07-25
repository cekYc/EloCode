package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStreamClient wraps a Redis client for event-driven matchmaking
// via Redis Streams. Streams are segmented by language and difficulty:
//
//	elocode:questions:{language}:{difficulty}
type RedisStreamClient struct {
	client    *redis.Client
	groupName string
}

// NewRedisStreamClient connects to Redis with retry logic.
// Returns nil (no error) if redisURL is empty — this lets callers skip Redis
// gracefully without changing every call site.
func NewRedisStreamClient(redisURL string) (*RedisStreamClient, error) {
	if redisURL == "" {
		return nil, nil
	}

	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_URL: %w", err)
	}

	client := redis.NewClient(opts)

	// Retry connection up to 5 times
	ctx := context.Background()
	var lastErr error
	for i := 0; i < 5; i++ {
		if lastErr = client.Ping(ctx).Err(); lastErr == nil {
			break
		}
		log.Printf("[Redis] Connection attempt %d/5 failed: %v", i+1, lastErr)
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	if lastErr != nil {
		return nil, fmt.Errorf("redis connection failed after retries: %w", lastErr)
	}

	log.Println("[Redis] Connected successfully")
	return &RedisStreamClient{
		client:    client,
		groupName: "elocode-matchers",
	}, nil
}

// streamKey returns the Redis Stream key for a language+difficulty segment.
func streamKey(language, difficulty string) string {
	return fmt.Sprintf("elocode:questions:%s:%s",
		strings.ToLower(language), strings.ToLower(difficulty))
}

// PublishQuestion adds a queue item to the appropriate Redis Stream.
func (r *RedisStreamClient) PublishQuestion(item *QueueItem) error {
	if r == nil {
		return nil
	}

	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("marshal queue item: %w", err)
	}

	ctx := context.Background()
	key := streamKey(item.Language, item.Difficulty)

	_, err = r.client.XAdd(ctx, &redis.XAddArgs{
		Stream: key,
		MaxLen: 1000, // Auto-trim to 1000 entries
		Approx: true,
		Values: map[string]interface{}{
			"data":       string(data),
			"questionId": item.QuestionID,
			"authorId":   item.AuthorID,
			"language":   item.Language,
			"difficulty": item.Difficulty,
			"bounty":     item.Bounty,
		},
	}).Result()
	if err != nil {
		return fmt.Errorf("XADD to %s: %w", key, err)
	}

	log.Printf("[Redis] Published question %s to stream %s", item.QuestionID, key)
	return nil
}

// ensureGroup creates a consumer group if it does not already exist.
func (r *RedisStreamClient) ensureGroup(ctx context.Context, stream string) {
	err := r.client.XGroupCreateMkStream(ctx, stream, r.groupName, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Printf("[Redis] Failed to create group %s on %s: %v", r.groupName, stream, err)
	}
}

// ConsumeQuestions reads items from a stream via a consumer group and calls
// handler for each item. This blocks until the context is cancelled.
func (r *RedisStreamClient) ConsumeQuestions(ctx context.Context, language, difficulty string, handler func(*QueueItem)) error {
	if r == nil {
		return nil
	}

	stream := streamKey(language, difficulty)
	r.ensureGroup(ctx, stream)

	consumerName := fmt.Sprintf("consumer-%d", time.Now().UnixNano())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		results, err := r.client.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    r.groupName,
			Consumer: consumerName,
			Streams:  []string{stream, ">"},
			Count:    10,
			Block:    5 * time.Second,
		}).Result()
		if err != nil {
			if err == redis.Nil {
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			log.Printf("[Redis] XREADGROUP error on %s: %v", stream, err)
			time.Sleep(time.Second)
			continue
		}

		for _, xstream := range results {
			for _, msg := range xstream.Messages {
				dataStr, ok := msg.Values["data"].(string)
				if !ok {
					continue
				}
				var item QueueItem
				if err := json.Unmarshal([]byte(dataStr), &item); err != nil {
					log.Printf("[Redis] Failed to unmarshal item from stream: %v", err)
					continue
				}

				handler(&item)

				// Acknowledge the message
				r.client.XAck(ctx, stream, r.groupName, msg.ID)
			}
		}
	}
}

// GetStreamStats returns the length of each known stream as a map.
func (r *RedisStreamClient) GetStreamStats() map[string]int64 {
	if r == nil {
		return nil
	}

	ctx := context.Background()
	stats := make(map[string]int64)

	languages := []string{"go", "rust", "python", "javascript", "typescript", "c", "c++", "java"}
	difficulties := []string{"easy", "medium", "hard", "expert"}

	for _, lang := range languages {
		for _, diff := range difficulties {
			key := streamKey(lang, diff)
			length, err := r.client.XLen(ctx, key).Result()
			if err != nil || length == 0 {
				continue
			}
			stats[key] = length
		}
	}
	return stats
}

// GetPendingItems reads all pending items from a specific stream.
func (r *RedisStreamClient) GetPendingItems(language, difficulty string) ([]*QueueItem, error) {
	if r == nil {
		return nil, nil
	}

	ctx := context.Background()
	key := streamKey(language, difficulty)

	msgs, err := r.client.XRange(ctx, key, "-", "+").Result()
	if err != nil {
		return nil, fmt.Errorf("XRANGE %s: %w", key, err)
	}

	items := make([]*QueueItem, 0, len(msgs))
	for _, msg := range msgs {
		dataStr, ok := msg.Values["data"].(string)
		if !ok {
			continue
		}
		var item QueueItem
		if err := json.Unmarshal([]byte(dataStr), &item); err != nil {
			continue
		}
		items = append(items, &item)
	}
	return items, nil
}

// Close shuts down the Redis connection.
func (r *RedisStreamClient) Close() error {
	if r == nil {
		return nil
	}
	return r.client.Close()
}

// Ping checks if Redis is reachable.
func (r *RedisStreamClient) Ping() bool {
	if r == nil {
		return false
	}
	return r.client.Ping(context.Background()).Err() == nil
}
