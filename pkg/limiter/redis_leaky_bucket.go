package limiter

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisLeakyBucket struct {
	client *redis.Client
	cfg    Config
	prefix string
}

func NewRedisLeakyBucket(addr string, cfg Config, prefix string) (*RedisLeakyBucket, error) {
	if cfg.Capacity <= 0 || cfg.Rate <= 0 {
		return nil, errors.New("capacity and rate must be positive")
	}

	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}

	return &RedisLeakyBucket{client: client, cfg: cfg, prefix: prefix}, nil
}

func (r *RedisLeakyBucket) allowScript(ctx context.Context, key string) (bool, error) {
	script := redis.NewScript(`
local key = KEYS[1]
local capacity = tonumber(ARGV[1])
local rate = tonumber(ARGV[2])
local now = tonumber(ARGV[3])
local amount = tonumber(ARGV[4])
local data = redis.call("HMGET", key, "water", "last")
local water = tonumber(data[1]) or 0
local last = tonumber(data[2]) or now
local elapsed = math.max(0, now - last) / 1000
local leaked = elapsed * rate
water = math.max(0, water - leaked) + amount
local allowed = 0
if water <= capacity then
    allowed = 1
end
redis.call("HMSET", key, "water", water, "last", now)
redis.call("PEXPIRE", key, math.ceil((capacity / rate) * 2000))
return allowed
`)

	redisKey := r.prefix + ":" + key
	result, err := script.Run(ctx, r.client, []string{redisKey}, r.cfg.Capacity, r.cfg.Rate, time.Now().UnixMilli(), 1).Int()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

func (r *RedisLeakyBucket) Allow(ctx context.Context, key string) (bool, error) {
	return r.allowScript(ctx, key)
}

func (r *RedisLeakyBucket) Close() error {
	return r.client.Close()
}
