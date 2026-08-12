// Package redism нь Redis клиент, кэш, түгжээ (§40).
//
// Redis нь КЭШ ба ЗОХИЦУУЛАГЧ — бүртгэлийн эх сурвалж БИШ.
// Redis бүрэн устгагдсан ч систем ажиллана (хэрэглэгч дахин нэвтэрнэ).
package redism

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// Түлхүүрийн угтварууд (§40). Клиентийн `prefix` дээр залгагдана.
const (
	KeyToken        = "TOKEN:"          // access token (opaque uuid) → JWT
	KeyRefresh      = "REFRESH:"        // refresh token → сесс
	KeyLoginAttempt = "LOGIN_ATTEMPT:"  // нэвтрэх оролдлого
	KeyDashboard    = "DASHBOARD:"      // хяналтын самбарын кэш
	KeyQueue        = "QUEUE:"          // ажлын дараалал
	KeyJobIdem      = "JOB_IDEM:"       // job idempotency
	KeyRecomputeLck = "RECOMPUTE_LOCK:" // дахин тооцооллын түгжээ
	KeyRate         = "RATE:"           // rate limit
	KeyDeviceLock   = "DEVICE_LOCK:"    // төхөөрөмжийн синк түгжээ
)

// ErrNotFound — түлхүүр байхгүй.
var ErrNotFound = errors.New("redis: түлхүүр олдсонгүй")

// RedisClient нь go-redis клиентийг угтвартай болгож бүрхэнэ.
// Доод түвшний бүх метод (`*redis.Client`) хэвээр нээлттэй — гэхдээ тэдгээр
// нь угтвар залгахгүй тул `K()`-ээр түлхүүрээ бэлдэнэ.
type RedisClient struct {
	*redis.Client
	prefix string
}

// New — холболт үүсгэнэ (ping хийхгүй; `Ping`-ийг main.go дуудна).
func New(addr, password, prefix string, idleTimeoutSec int) *RedisClient {
	if idleTimeoutSec <= 0 {
		idleTimeoutSec = 30
	}
	return &RedisClient{
		Client: redis.NewClient(&redis.Options{
			Network:     "tcp",
			Addr:        addr,
			Password:    password,
			DB:          0,
			PoolSize:    20,
			DialTimeout: time.Duration(idleTimeoutSec) * time.Second,
		}),
		prefix: prefix,
	}
}

// K — угтвартай бүтэн түлхүүр: K(KeyToken, id) → "TA_TOKEN:<id>".
func (r *RedisClient) K(parts ...string) string {
	key := r.prefix
	for _, p := range parts {
		key += p
	}
	return key
}

// ── Угтвартай энгийн үйлдлүүд ────────────────────────────────────────────

func (r *RedisClient) SetKey(ctx context.Context, key, value string, ttl time.Duration) error {
	return r.Set(ctx, r.K(key), value, ttl).Err()
}

func (r *RedisClient) GetKey(ctx context.Context, key string) (string, error) {
	val, err := r.Get(ctx, r.K(key)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrNotFound
	}
	return val, err
}

func (r *RedisClient) DelKey(ctx context.Context, keys ...string) error {
	full := make([]string, len(keys))
	for i, k := range keys {
		full[i] = r.K(k)
	}
	return r.Del(ctx, full...).Err()
}

func (r *RedisClient) ExistsKey(ctx context.Context, key string) (bool, error) {
	n, err := r.Exists(ctx, r.K(key)).Result()
	return n > 0, err
}

// IncrKey — тоолуур нэмээд TTL тавина (нэвтрэх оролдлого, rate limit).
func (r *RedisClient) IncrKey(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	full := r.K(key)
	pipe := r.TxPipeline()
	incr := pipe.Incr(ctx, full)
	pipe.Expire(ctx, full, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return incr.Val(), nil
}

// ── Түгжээ ───────────────────────────────────────────────────────────────

// Lock — SET NX түгжээ. Дахин тооцоолол, төхөөрөмжийн синк давхардахаас
// хамгаална (§39, §40).
func (r *RedisClient) Lock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	return r.SetNX(ctx, r.K(key), "1", ttl).Result()
}

func (r *RedisClient) Unlock(ctx context.Context, key string) error {
	return r.Del(ctx, r.K(key)).Err()
}

// PingCtx — /ready endpoint-д.
func (r *RedisClient) PingCtx(ctx context.Context) error {
	return r.Ping(ctx).Err()
}
