package redis

import (
	"context"
	"crypto/tls"
	"fmt"
	"strings"
	"time"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
	"github.com/redis/go-redis/v9"
	"github.com/samber/do/v2"
)

type Client struct {
	rdb       *redis.Client
	Namespace string
}

var rdb *redis.Client

type redisConfig struct {
	RedisURL          string `env:"REDIS_URL"`
	RedisDB           int    `env:"REDIS_DB"`
	RedisPassword     string `env:"REDIS_PASSWORD"`
	RedisCacheRefresh string `env:"REDIS_CACHE_REFRESH"`
}

func connectRedis() *redis.Client {
	cfg := &redisConfig{}
	config.Load(cfg)

	log.WithField("redis_config", cfg).Info("redis config")
	opt, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		log.WithError(err).Panic("Failed to parse redus url")
	}

	opt.MaxRetries = 10
	opt.DialTimeout = time.Second * 30
	if strings.HasPrefix(strings.ToLower(cfg.RedisURL), "rediss://") {
		opt.TLSConfig = &tls.Config{}
	}

	rdb = redis.NewClient(opt)

	// Test redis connection
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if _, err := rdb.Ping(ctx).Result(); err != nil {
		log.Panic("unable to connect to redis: %s", err)
	}

	log.Info("connected to redis DB")
	return rdb
}

func NewClient(i do.Injector) (*Client, error) {
	return &Client{rdb: connectRedis(), Namespace: config.Instance.Namespace}, nil
}

// Raw returns the underlying go-redis client.
func (c *Client) Raw() *redis.Client {
	return c.rdb
}

func (c *Client) Get(ctx context.Context, key string) (string, error) {
	key = fmt.Sprintf("%s-%s", c.Namespace, key)
	return c.rdb.Get(ctx, key).Result()
}

func (c *Client) Set(ctx context.Context, key, value string, expiration time.Duration) error {
	key = fmt.Sprintf("%s-%s", c.Namespace, key)
	_, err := c.rdb.Set(ctx, key, value, expiration).Result()
	return err
}

func (c *Client) IncrWithExpire(ctx context.Context, key string, expiration time.Duration) (int64, error) {
	key = fmt.Sprintf("%s-%s", c.Namespace, key)
	count, err := c.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		_, err = c.rdb.Expire(ctx, key, expiration).Result()
		if err != nil {
			return 0, err
		}
	}
	return count, nil
}

func (c *Client) Delete(ctx context.Context, key string) error {
	key = fmt.Sprintf("%s-%s", c.Namespace, key)
	return c.rdb.Del(ctx, key).Err()
}

func (c *Client) Close() {
	err := c.rdb.Close()
	if err != nil {
		log.Errorf("Failed to close redis connection: %v", err)
	}
}
