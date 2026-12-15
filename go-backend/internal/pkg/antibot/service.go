package antibot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"commerce-platform/internal/pkg/config"
	"commerce-platform/internal/pkg/metrics"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var (
	ErrRateLimited        = errors.New("verification rate limit exceeded")
	ErrBudgetExceeded     = errors.New("verification delivery budget exceeded")
	ErrCircuitOpen        = errors.New("verification delivery circuit is open")
	ErrServiceUnavailable = errors.New("anti-abuse service is unavailable")
)

type Service struct {
	redis  redis.UniversalClient
	config config.AntiAbuseConfig
}

func New(redisClient redis.UniversalClient, cfg config.AntiAbuseConfig) *Service {
	if redisClient == nil {
		return nil
	}
	return &Service{
		redis:  redisClient,
		config: cfg,
	}
}

func (s *Service) Guard(ctx context.Context, channel, destination, ip string) error {
	if s == nil {
		return nil
	}
	return s.acquireDeliveryBudget(ctx, channel, destination, ip)
}

func (s *Service) RecordDeliveryResult(channel string, success bool) {
	result := "failed"
	if success {
		result = "success"
	}
	metrics.VerificationSendAttempts.WithLabelValues(normalizeChannel(channel), result).Inc()
}

func (s *Service) acquireDeliveryBudget(ctx context.Context, channel, destination, ip string) error {
	if s.redis == nil {
		return ErrServiceUnavailable
	}

	channel = normalizeChannel(channel)
	destinationKey := digestKey(destination)
	ipKey := digestKey(ip)
	now := time.Now().Unix()
	keys := []string{
		"commerce_platform:verification:ip:" + channel + ":" + ipKey,
		"commerce_platform:verification:destination:" + channel + ":" + destinationKey,
		"commerce_platform:verification:daily:" + channel + ":" + time.Now().UTC().Format("20060102") + ":" + destinationKey,
		"commerce_platform:verification:global:" + channel,
		"commerce_platform:verification:circuit:" + channel,
	}

	result, err := s.redis.Eval(ctx, deliveryBudgetScript, keys, []interface{}{
		now,
		s.config.VerificationIPWindowSeconds,
		s.config.VerificationDestinationWindowSeconds,
		s.config.VerificationDailyLimit,
		s.config.VerificationGlobalWindowSeconds,
		s.config.VerificationGlobalLimit,
		s.config.VerificationCircuitSeconds,
		uuid.NewString(),
	}).Int()
	if err != nil {
		return ErrServiceUnavailable
	}

	switch result {
	case 0:
		metrics.VerificationSendAttempts.WithLabelValues(channel, "accepted").Inc()
		return nil
	case 1:
		metrics.VerificationBudgetRejections.WithLabelValues(channel, "ip").Inc()
		return ErrRateLimited
	case 2:
		metrics.VerificationBudgetRejections.WithLabelValues(channel, "destination").Inc()
		return ErrRateLimited
	case 3:
		metrics.VerificationBudgetRejections.WithLabelValues(channel, "daily").Inc()
		return ErrRateLimited
	case 4:
		metrics.VerificationBudgetRejections.WithLabelValues(channel, "global").Inc()
		if s.isCircuitOpen(ctx, keys[4]) {
			return ErrCircuitOpen
		}
		return ErrBudgetExceeded
	default:
		return fmt.Errorf("%w: unexpected limiter result", ErrServiceUnavailable)
	}
}

func (s *Service) isCircuitOpen(ctx context.Context, key string) bool {
	if s.redis == nil {
		return false
	}
	value, err := s.redis.Exists(ctx, key).Result()
	return err == nil && value > 0
}

func normalizeChannel(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "unknown"
	}
	return value
}

func digestKey(value string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(value))))
	return hex.EncodeToString(sum[:])
}

const deliveryBudgetScript = `
local now = tonumber(ARGV[1])
local ip_window = tonumber(ARGV[2])
local destination_window = tonumber(ARGV[3])
local daily_limit = tonumber(ARGV[4])
local global_window = tonumber(ARGV[5])
local global_limit = tonumber(ARGV[6])
local circuit_seconds = tonumber(ARGV[7])
local member = ARGV[8]

if redis.call("EXISTS", KEYS[5]) == 1 then
  return 4
end
if redis.call("EXISTS", KEYS[1]) == 1 then
  return 1
end
if tonumber(redis.call("GET", KEYS[2]) or "0") >= 1 then
  return 2
end
if tonumber(redis.call("GET", KEYS[3]) or "0") >= daily_limit then
  return 3
end

redis.call("ZREMRANGEBYSCORE", KEYS[4], 0, now - global_window)
if redis.call("ZCARD", KEYS[4]) >= global_limit then
  redis.call("SET", KEYS[5], "1", "EX", circuit_seconds)
  return 4
end

redis.call("SET", KEYS[1], "1", "EX", ip_window)
local destination_count = redis.call("INCR", KEYS[2])
if destination_count == 1 then
  redis.call("EXPIRE", KEYS[2], destination_window)
end
local daily_count = redis.call("INCR", KEYS[3])
if daily_count == 1 then
  redis.call("EXPIRE", KEYS[3], 172800)
end
redis.call("ZADD", KEYS[4], now, member)
redis.call("EXPIRE", KEYS[4], global_window + circuit_seconds)
return 0
`
