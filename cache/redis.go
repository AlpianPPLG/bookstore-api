package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
	ctx    context.Context
}

func NewRedisCache(addr, password string, db int) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisCache{
		client: rdb,
		ctx:    context.Background(),
	}
}

func (rc *RedisCache) Set(key string, value interface{}, expiration time.Duration) error {
	jsonData, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return rc.client.Set(rc.ctx, key, jsonData, expiration).Err()
}

func (rc *RedisCache) Get(key string, dest interface{}) error {
	val, err := rc.client.Get(rc.ctx, key).Result()
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(val), dest)
}

func (rc *RedisCache) Delete(key string) error {
	return rc.client.Del(rc.ctx, key).Err()
}

func (rc *RedisCache) DeletePattern(pattern string) error {
	keys, err := rc.client.Keys(rc.ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return rc.client.Del(rc.ctx, keys...).Err()
	}

	return nil
}

// Cache key generators
func BookCacheKey(id int) string {
	return fmt.Sprintf("book:%d", id)
}

func BooksCacheKey(filter string) string {
	return fmt.Sprintf("books:%s", filter)
}

func CategoryCacheKey(id int) string {
	return fmt.Sprintf("category:%d", id)
}

func CategoriesCacheKey() string {
	return "categories:all"
}
