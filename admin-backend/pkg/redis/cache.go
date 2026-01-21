package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Cache provides high-level caching operations
type Cache struct {
	client *Client
	prefix string
}

// NewCache creates a new Cache instance
func NewCache(client *Client, prefix string) *Cache {
	return &Cache{client: client, prefix: prefix}
}

// key returns the full cache key with prefix
func (c *Cache) key(key string) string {
	if c.prefix == "" {
		return key
	}
	return fmt.Sprintf("%s:%s", c.prefix, key)
}

// Client returns the underlying Redis client
func (c *Cache) Client() *Client {
	return c.client
}

// Set sets a string value with expiration
func (c *Cache) Set(ctx context.Context, key string, value string, expiration time.Duration) error {
	return c.client.Set(ctx, c.key(key), value, expiration)
}

// Get gets a string value
func (c *Cache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, c.key(key))
}

// SetJSON sets a JSON value with expiration
func (c *Cache) SetJSON(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return c.client.Set(ctx, c.key(key), data, expiration)
}

// GetJSON gets a JSON value
func (c *Cache) GetJSON(ctx context.Context, key string, dest interface{}) error {
	data, err := c.client.Get(ctx, c.key(key))
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// Delete deletes a cache key
func (c *Cache) Delete(ctx context.Context, key string) error {
	return c.client.Delete(ctx, c.key(key))
}

// DeleteMultiple deletes multiple cache keys
func (c *Cache) DeleteMultiple(ctx context.Context, keys ...string) error {
	prefixedKeys := make([]string, len(keys))
	for i, key := range keys {
		prefixedKeys[i] = c.key(key)
	}
	return c.client.Delete(ctx, prefixedKeys...)
}

// Exists checks if a key exists
func (c *Cache) Exists(ctx context.Context, key string) (bool, error) {
	return c.client.Exists(ctx, c.key(key))
}

// GetOrSet gets a value or sets it if not exists
func (c *Cache) GetOrSet(ctx context.Context, key string, dest interface{}, expiration time.Duration, fn func() (interface{}, error)) error {
	// Try to get from cache
	err := c.GetJSON(ctx, key, dest)
	if err == nil {
		return nil
	}

	// Get from source
	value, err := fn()
	if err != nil {
		return err
	}

	// Set to cache
	if err := c.SetJSON(ctx, key, value, expiration); err != nil {
		// Log error but don't fail
		fmt.Printf("failed to set cache: %v\n", err)
	}

	// Copy value to dest
	data, _ := json.Marshal(value)
	return json.Unmarshal(data, dest)
}

// Lock acquires a distributed lock
func (c *Cache) Lock(ctx context.Context, key string, expiration time.Duration) (bool, error) {
	return c.client.SetNX(ctx, c.key("lock:"+key), "1", expiration)
}

// LockWithValue acquires a distributed lock with a specific value (for safe unlock)
func (c *Cache) LockWithValue(ctx context.Context, key string, value string, expiration time.Duration) (bool, error) {
	return c.client.SetNX(ctx, c.key("lock:"+key), value, expiration)
}

// Unlock releases a distributed lock
func (c *Cache) Unlock(ctx context.Context, key string) error {
	return c.client.Delete(ctx, c.key("lock:"+key))
}

// UnlockWithValue releases a distributed lock only if the value matches (safe unlock)
func (c *Cache) UnlockWithValue(ctx context.Context, key string, value string) (bool, error) {
	lockKey := c.key("lock:" + key)
	// Use Lua script for atomic check-and-delete
	script := redis.NewScript(`
		if redis.call("get", KEYS[1]) == ARGV[1] then
			return redis.call("del", KEYS[1])
		else
			return 0
		end
	`)
	result, err := script.Run(ctx, c.client.Client(), []string{lockKey}, value).Int64()
	if err != nil {
		return false, err
	}
	return result == 1, nil
}

// Increment increments a counter
func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, c.key(key))
}

// IncrementBy increments a counter by a specific amount
func (c *Cache) IncrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.client.IncrBy(ctx, c.key(key), value)
}

// Decrement decrements a counter
func (c *Cache) Decrement(ctx context.Context, key string) (int64, error) {
	return c.client.Decr(ctx, c.key(key))
}

// DecrementBy decrements a counter by a specific amount
func (c *Cache) DecrementBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.client.DecrBy(ctx, c.key(key), value)
}

// SetExpire sets expiration on a key
func (c *Cache) SetExpire(ctx context.Context, key string, expiration time.Duration) error {
	return c.client.Expire(ctx, c.key(key), expiration)
}

// TTL returns the remaining time to live of a key
func (c *Cache) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, c.key(key))
}

// ============================================================================
// Rate Limiting Functions
// ============================================================================

// RateLimitResult contains the result of a rate limit check
type RateLimitResult struct {
	Allowed   bool
	Remaining int64
	ResetAt   time.Time
}

// CheckRateLimit checks if a request is within rate limit using sliding window
func (c *Cache) CheckRateLimit(ctx context.Context, key string, limit int64, window time.Duration) (*RateLimitResult, error) {
	now := time.Now()
	windowStart := now.Add(-window).UnixNano()
	rateLimitKey := c.key("ratelimit:" + key)

	// Use pipeline for atomic operations
	pipe := c.client.Pipeline()

	// Remove old entries outside the window
	pipe.ZRemRangeByScore(ctx, rateLimitKey, "0", fmt.Sprintf("%d", windowStart))

	// Count current entries in window
	countCmd := pipe.ZCard(ctx, rateLimitKey)

	// Execute pipeline
	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("rate limit check failed: %w", err)
	}

	count := countCmd.Val()

	result := &RateLimitResult{
		Allowed:   count < limit,
		Remaining: limit - count - 1,
		ResetAt:   now.Add(window),
	}

	if result.Remaining < 0 {
		result.Remaining = 0
	}

	if result.Allowed {
		// Add current request to the window
		pipe2 := c.client.Pipeline()
		pipe2.ZAdd(ctx, rateLimitKey, &redis.Z{
			Score:  float64(now.UnixNano()),
			Member: fmt.Sprintf("%d", now.UnixNano()),
		})
		pipe2.Expire(ctx, rateLimitKey, window)
		_, err = pipe2.Exec(ctx)
		if err != nil {
			return nil, fmt.Errorf("rate limit update failed: %w", err)
		}
	}

	return result, nil
}

// SimpleRateLimit performs a simple rate limit check using fixed window
func (c *Cache) SimpleRateLimit(ctx context.Context, key string, limit int64, window time.Duration) (bool, error) {
	rateLimitKey := c.key("ratelimit:" + key)

	count, err := c.client.Incr(ctx, rateLimitKey)
	if err != nil {
		return false, err
	}

	// Set expiration on first request
	if count == 1 {
		if err := c.client.Expire(ctx, rateLimitKey, window); err != nil {
			return false, err
		}
	}

	return count <= limit, nil
}

// ============================================================================
// Session Management Functions
// ============================================================================

// Session represents a user session
type Session struct {
	UserID    string                 `json:"user_id"`
	TenantID  string                 `json:"tenant_id,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	ExpiresAt time.Time              `json:"expires_at"`
}

// SetSession stores a session
func (c *Cache) SetSession(ctx context.Context, sessionID string, session *Session, expiration time.Duration) error {
	session.ExpiresAt = time.Now().Add(expiration)
	return c.SetJSON(ctx, "session:"+sessionID, session, expiration)
}

// GetSession retrieves a session
func (c *Cache) GetSession(ctx context.Context, sessionID string) (*Session, error) {
	var session Session
	err := c.GetJSON(ctx, "session:"+sessionID, &session)
	if err != nil {
		return nil, err
	}
	return &session, nil
}

// DeleteSession removes a session
func (c *Cache) DeleteSession(ctx context.Context, sessionID string) error {
	return c.Delete(ctx, "session:"+sessionID)
}

// RefreshSession extends session expiration
func (c *Cache) RefreshSession(ctx context.Context, sessionID string, expiration time.Duration) error {
	session, err := c.GetSession(ctx, sessionID)
	if err != nil {
		return err
	}
	return c.SetSession(ctx, sessionID, session, expiration)
}

// ============================================================================
// Hash Operations for Complex Objects
// ============================================================================

// HSet sets a hash field
func (c *Cache) HSet(ctx context.Context, key, field string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}
	return c.client.HSet(ctx, c.key(key), field, data)
}

// HGet gets a hash field
func (c *Cache) HGet(ctx context.Context, key, field string, dest interface{}) error {
	data, err := c.client.HGet(ctx, c.key(key), field)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(data), dest)
}

// HGetAll gets all hash fields
func (c *Cache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.client.HGetAll(ctx, c.key(key))
}

// HDel deletes hash fields
func (c *Cache) HDel(ctx context.Context, key string, fields ...string) error {
	return c.client.HDel(ctx, c.key(key), fields...)
}

// ============================================================================
// List Operations for Queues
// ============================================================================

// LPush pushes values to the left of a list
func (c *Cache) LPush(ctx context.Context, key string, values ...interface{}) error {
	return c.client.LPush(ctx, c.key(key), values...)
}

// RPush pushes values to the right of a list
func (c *Cache) RPush(ctx context.Context, key string, values ...interface{}) error {
	return c.client.RPush(ctx, c.key(key), values...)
}

// LPop removes and returns the first element of a list
func (c *Cache) LPop(ctx context.Context, key string) (string, error) {
	return c.client.LPop(ctx, c.key(key))
}

// RPop removes and returns the last element of a list
func (c *Cache) RPop(ctx context.Context, key string) (string, error) {
	return c.client.RPop(ctx, c.key(key))
}

// LRange gets a range of list elements
func (c *Cache) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.LRange(ctx, c.key(key), start, stop)
}

// LLen returns the length of a list
func (c *Cache) LLen(ctx context.Context, key string) (int64, error) {
	return c.client.LLen(ctx, c.key(key))
}

// ============================================================================
// Set Operations
// ============================================================================

// SAdd adds members to a set
func (c *Cache) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return c.client.SAdd(ctx, c.key(key), members...)
}

// SRem removes members from a set
func (c *Cache) SRem(ctx context.Context, key string, members ...interface{}) error {
	return c.client.SRem(ctx, c.key(key), members...)
}

// SMembers gets all members of a set
func (c *Cache) SMembers(ctx context.Context, key string) ([]string, error) {
	return c.client.SMembers(ctx, c.key(key))
}

// SIsMember checks if a member is in a set
func (c *Cache) SIsMember(ctx context.Context, key string, member interface{}) (bool, error) {
	return c.client.SIsMember(ctx, c.key(key), member)
}

// SCard returns the number of members in a set
func (c *Cache) SCard(ctx context.Context, key string) (int64, error) {
	return c.client.SCard(ctx, c.key(key))
}

// ============================================================================
// Sorted Set Operations (for leaderboards, rankings)
// ============================================================================

// ZAdd adds members to a sorted set
func (c *Cache) ZAdd(ctx context.Context, key string, members ...*redis.Z) error {
	return c.client.ZAdd(ctx, c.key(key), members...)
}

// ZRange returns members in a sorted set by index range
func (c *Cache) ZRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.client.ZRange(ctx, c.key(key), start, stop)
}

// ZRangeByScore returns members in a sorted set by score range
func (c *Cache) ZRangeByScore(ctx context.Context, key string, opt *redis.ZRangeBy) ([]string, error) {
	return c.client.ZRangeByScore(ctx, c.key(key), opt)
}

// ZRem removes members from a sorted set
func (c *Cache) ZRem(ctx context.Context, key string, members ...interface{}) error {
	return c.client.ZRem(ctx, c.key(key), members...)
}

// ZScore returns the score of a member in a sorted set
func (c *Cache) ZScore(ctx context.Context, key string, member string) (float64, error) {
	return c.client.ZScore(ctx, c.key(key), member)
}

// ZCard returns the number of members in a sorted set
func (c *Cache) ZCard(ctx context.Context, key string) (int64, error) {
	return c.client.ZCard(ctx, c.key(key))
}

// ============================================================================
// Common Cache Key Patterns
// ============================================================================

// Cache key patterns for different domains
const (
	// User related keys
	KeyUserToken    = "user:token:%s"
	KeyUserInfo     = "user:info:%s"
	KeyUserSession  = "user:session:%s"
	KeyUserPermissions = "user:permissions:%s"

	// Tenant related keys
	KeyTenantConfig    = "tenant:config:%s"
	KeyTenantStatus    = "tenant:status:%s"
	KeyTenantHeartbeat = "tenant:heartbeat:%s"
	KeyTenantTraffic   = "tenant:traffic:%s"

	// Live room related keys
	KeyRoomOnline     = "room:online:%s"
	KeyRoomViewers    = "room:viewers:%s"
	KeyRoomDanmaku    = "room:danmaku:%s"
	KeyRoomProducts   = "room:products:%s"
	KeyRoomStats      = "room:stats:%s"
	KeyRoomPushURL    = "room:pushurl:%s"

	// Product related keys
	KeyProductStock   = "product:stock:%s"
	KeyProductInfo    = "product:info:%s"
	KeyProductList    = "product:list:%s"
	KeyCategoryList   = "category:list:%s"

	// Order related keys
	KeyOrderLock      = "order:lock:%s"
	KeyOrderInfo      = "order:info:%s"
	KeyOrderPayment   = "order:payment:%s"

	// Rate limiting keys
	KeyRateLimit      = "rate:limit:%s:%s"
	KeyAPIRateLimit   = "api:ratelimit:%s:%s"

	// Commission related keys
	KeyCommissionCalc = "commission:calc:%s"
	KeyPromoterInfo   = "promoter:info:%s"

	// Message related keys
	KeyMessageQueue   = "message:queue:%s"
	KeyNotification   = "notification:%s"
)

// ============================================================================
// Cache Key Generator Functions
// ============================================================================

// UserTokenKey returns the cache key for user token
func UserTokenKey(userID string) string {
	return fmt.Sprintf(KeyUserToken, userID)
}

// UserInfoKey returns the cache key for user info
func UserInfoKey(userID string) string {
	return fmt.Sprintf(KeyUserInfo, userID)
}

// UserSessionKey returns the cache key for user session
func UserSessionKey(sessionID string) string {
	return fmt.Sprintf(KeyUserSession, sessionID)
}

// UserPermissionsKey returns the cache key for user permissions
func UserPermissionsKey(userID string) string {
	return fmt.Sprintf(KeyUserPermissions, userID)
}

// TenantConfigKey returns the cache key for tenant config
func TenantConfigKey(tenantID string) string {
	return fmt.Sprintf(KeyTenantConfig, tenantID)
}

// TenantStatusKey returns the cache key for tenant status
func TenantStatusKey(tenantID string) string {
	return fmt.Sprintf(KeyTenantStatus, tenantID)
}

// TenantHeartbeatKey returns the cache key for tenant heartbeat
func TenantHeartbeatKey(tenantID string) string {
	return fmt.Sprintf(KeyTenantHeartbeat, tenantID)
}

// TenantTrafficKey returns the cache key for tenant traffic
func TenantTrafficKey(tenantID string) string {
	return fmt.Sprintf(KeyTenantTraffic, tenantID)
}

// RoomOnlineKey returns the cache key for room online count
func RoomOnlineKey(roomID string) string {
	return fmt.Sprintf(KeyRoomOnline, roomID)
}

// RoomViewersKey returns the cache key for room viewers set
func RoomViewersKey(roomID string) string {
	return fmt.Sprintf(KeyRoomViewers, roomID)
}

// RoomDanmakuKey returns the cache key for room danmaku list
func RoomDanmakuKey(roomID string) string {
	return fmt.Sprintf(KeyRoomDanmaku, roomID)
}

// RoomProductsKey returns the cache key for room products
func RoomProductsKey(roomID string) string {
	return fmt.Sprintf(KeyRoomProducts, roomID)
}

// RoomStatsKey returns the cache key for room statistics
func RoomStatsKey(roomID string) string {
	return fmt.Sprintf(KeyRoomStats, roomID)
}

// RoomPushURLKey returns the cache key for room push URL
func RoomPushURLKey(roomID string) string {
	return fmt.Sprintf(KeyRoomPushURL, roomID)
}

// ProductStockKey returns the cache key for product stock
func ProductStockKey(skuID string) string {
	return fmt.Sprintf(KeyProductStock, skuID)
}

// ProductInfoKey returns the cache key for product info
func ProductInfoKey(productID string) string {
	return fmt.Sprintf(KeyProductInfo, productID)
}

// ProductListKey returns the cache key for product list
func ProductListKey(categoryID string) string {
	return fmt.Sprintf(KeyProductList, categoryID)
}

// CategoryListKey returns the cache key for category list
func CategoryListKey(tenantID string) string {
	return fmt.Sprintf(KeyCategoryList, tenantID)
}

// OrderLockKey returns the cache key for order lock
func OrderLockKey(orderID string) string {
	return fmt.Sprintf(KeyOrderLock, orderID)
}

// OrderInfoKey returns the cache key for order info
func OrderInfoKey(orderID string) string {
	return fmt.Sprintf(KeyOrderInfo, orderID)
}

// OrderPaymentKey returns the cache key for order payment
func OrderPaymentKey(orderID string) string {
	return fmt.Sprintf(KeyOrderPayment, orderID)
}

// RateLimitKey returns the cache key for rate limiting
func RateLimitKey(ip, path string) string {
	return fmt.Sprintf(KeyRateLimit, ip, path)
}

// APIRateLimitKey returns the cache key for API rate limiting
func APIRateLimitKey(userID, endpoint string) string {
	return fmt.Sprintf(KeyAPIRateLimit, userID, endpoint)
}

// CommissionCalcKey returns the cache key for commission calculation
func CommissionCalcKey(orderID string) string {
	return fmt.Sprintf(KeyCommissionCalc, orderID)
}

// PromoterInfoKey returns the cache key for promoter info
func PromoterInfoKey(promoterID string) string {
	return fmt.Sprintf(KeyPromoterInfo, promoterID)
}

// MessageQueueKey returns the cache key for message queue
func MessageQueueKey(queueName string) string {
	return fmt.Sprintf(KeyMessageQueue, queueName)
}

// NotificationKey returns the cache key for notification
func NotificationKey(userID string) string {
	return fmt.Sprintf(KeyNotification, userID)
}

// ============================================================================
// Cache Duration Constants
// ============================================================================

const (
	// Short-lived cache durations
	CacheDuration1Min   = 1 * time.Minute
	CacheDuration5Min   = 5 * time.Minute
	CacheDuration10Min  = 10 * time.Minute
	CacheDuration15Min  = 15 * time.Minute
	CacheDuration30Min  = 30 * time.Minute

	// Medium-lived cache durations
	CacheDuration1Hour  = 1 * time.Hour
	CacheDuration2Hour  = 2 * time.Hour
	CacheDuration6Hour  = 6 * time.Hour
	CacheDuration12Hour = 12 * time.Hour

	// Long-lived cache durations
	CacheDuration1Day   = 24 * time.Hour
	CacheDuration7Day   = 7 * 24 * time.Hour
	CacheDuration30Day  = 30 * 24 * time.Hour

	// Special durations
	SessionDuration     = 24 * time.Hour
	TokenDuration       = 7 * 24 * time.Hour
	LockDuration        = 30 * time.Second
	RateLimitWindow     = 1 * time.Minute
)
