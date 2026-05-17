package database

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"promptory-backend/config"
)

// NewRedisClient returns a *redis.Client configured from the provided RedisConfig.
// It supports both host:port (legacy) and redis:// URLs, and handles optional
// password authentication. The client is returned connected; callers should
// still call HealthCheck to verify.
func NewRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	opt, err := buildRedisOptions(cfg)
	if err != nil {
		return nil, err
	}
	return redis.NewClient(&opt), nil
}

// buildRedisOptions converts a RedisConfig into a redis.Options struct.
func buildRedisOptions(cfg config.RedisConfig) (redis.Options, error) {
	var (
		addr     string
		password string
		db       int
	)

	// Prefer REDIS_URL when set, falling back to individual host/port fields.
	if cfg.URL != "" {
		u, err := url.Parse(cfg.URL)
		if err != nil {
			return redis.Options{}, fmt.Errorf("parse REDIS_URL: %w", err)
		}
		addr = u.Host
		password, _ = u.User.Password()
		if u.Path != "" {
			db, _ = strconv.Atoi(u.Path[1:])
		}
	} else {
		addr = fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
		password = cfg.Password
		db = cfg.DB
	}

	return redis.Options{
		Addr:         addr,
		Password:     password,
		DB:           db,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	}, nil
}

// RedisHealthCheck verifies the Redis connection is alive via PING.
func RedisHealthCheck(ctx context.Context, client *redis.Client) error {
	if err := client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}
	return nil
}

// Subscribe returns a new Pub/Sub connection on the given channel.
// Callers are responsible for closing the returned *redis.PubSub.
func Subscribe(ctx context.Context, client *redis.Client, channel string) *redis.PubSub {
	return client.Subscribe(ctx, channel)
}