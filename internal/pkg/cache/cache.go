package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheService struct {
	client *redis.Client
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{
		client: client,
	}
}

func (c *CacheService) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return c.client.Set(ctx, key, data, expiration).Err()
}

func (c *CacheService) Get(key string, dest interface{}) error {
	ctx := context.Background()
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return nil // Cache miss
		}
		return fmt.Errorf("failed to get from cache: %w", err)
	}

	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("failed to unmarshal cache data: %w", err)
	}

	return nil
}

func (c *CacheService) Delete(key string) error {
	ctx := context.Background()
	return c.client.Del(ctx, key).Err()
}

func (c *CacheService) DeletePattern(pattern string) error {
	ctx := context.Background()
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()

	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			return err
		}
	}

	return iter.Err()
}

func (c *CacheService) GetOrSet(key string, expiration time.Duration, fetcher func() (interface{}, error), dest interface{}) error {
	// Try to get from cache
	if err := c.Get(key, dest); err == nil && dest != nil {
		return nil
	}

	// Fetch fresh data
	data, err := fetcher()
	if err != nil {
		return err
	}

	// Store in cache
	if err := c.Set(key, data, expiration); err != nil {
		// Log error but don't fail
		fmt.Printf("Failed to cache data: %v\n", err)
	}

	// Copy to dest
	dataJSON, _ := json.Marshal(data)
	return json.Unmarshal(dataJSON, dest)
}
