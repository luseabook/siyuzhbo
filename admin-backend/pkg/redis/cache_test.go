package redis

import (
	"testing"
	"time"
)

func TestCacheKeyGenerators(t *testing.T) {
	tests := []struct {
		name     string
		fn       func() string
		expected string
	}{
		{
			name:     "UserTokenKey",
			fn:       func() string { return UserTokenKey("user123") },
			expected: "user:token:user123",
		},
		{
			name:     "UserInfoKey",
			fn:       func() string { return UserInfoKey("user456") },
			expected: "user:info:user456",
		},
		{
			name:     "UserSessionKey",
			fn:       func() string { return UserSessionKey("session789") },
			expected: "user:session:session789",
		},
		{
			name:     "TenantConfigKey",
			fn:       func() string { return TenantConfigKey("tenant001") },
			expected: "tenant:config:tenant001",
		},
		{
			name:     "TenantStatusKey",
			fn:       func() string { return TenantStatusKey("tenant002") },
			expected: "tenant:status:tenant002",
		},
		{
			name:     "TenantHeartbeatKey",
			fn:       func() string { return TenantHeartbeatKey("tenant003") },
			expected: "tenant:heartbeat:tenant003",
		},
		{
			name:     "RoomOnlineKey",
			fn:       func() string { return RoomOnlineKey("room123") },
			expected: "room:online:room123",
		},
		{
			name:     "RoomViewersKey",
			fn:       func() string { return RoomViewersKey("room456") },
			expected: "room:viewers:room456",
		},
		{
			name:     "RoomDanmakuKey",
			fn:       func() string { return RoomDanmakuKey("room789") },
			expected: "room:danmaku:room789",
		},
		{
			name:     "ProductStockKey",
			fn:       func() string { return ProductStockKey("sku123") },
			expected: "product:stock:sku123",
		},
		{
			name:     "ProductInfoKey",
			fn:       func() string { return ProductInfoKey("prod456") },
			expected: "product:info:prod456",
		},
		{
			name:     "OrderLockKey",
			fn:       func() string { return OrderLockKey("order789") },
			expected: "order:lock:order789",
		},
		{
			name:     "RateLimitKey",
			fn:       func() string { return RateLimitKey("192.168.1.1", "/api/test") },
			expected: "rate:limit:192.168.1.1:/api/test",
		},
		{
			name:     "APIRateLimitKey",
			fn:       func() string { return APIRateLimitKey("user123", "/api/orders") },
			expected: "api:ratelimit:user123:/api/orders",
		},
		{
			name:     "CommissionCalcKey",
			fn:       func() string { return CommissionCalcKey("order123") },
			expected: "commission:calc:order123",
		},
		{
			name:     "PromoterInfoKey",
			fn:       func() string { return PromoterInfoKey("promoter456") },
			expected: "promoter:info:promoter456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.fn()
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestCacheDurationConstants(t *testing.T) {
	tests := []struct {
		name     string
		duration time.Duration
		expected time.Duration
	}{
		{"CacheDuration1Min", CacheDuration1Min, 1 * time.Minute},
		{"CacheDuration5Min", CacheDuration5Min, 5 * time.Minute},
		{"CacheDuration10Min", CacheDuration10Min, 10 * time.Minute},
		{"CacheDuration15Min", CacheDuration15Min, 15 * time.Minute},
		{"CacheDuration30Min", CacheDuration30Min, 30 * time.Minute},
		{"CacheDuration1Hour", CacheDuration1Hour, 1 * time.Hour},
		{"CacheDuration2Hour", CacheDuration2Hour, 2 * time.Hour},
		{"CacheDuration6Hour", CacheDuration6Hour, 6 * time.Hour},
		{"CacheDuration12Hour", CacheDuration12Hour, 12 * time.Hour},
		{"CacheDuration1Day", CacheDuration1Day, 24 * time.Hour},
		{"CacheDuration7Day", CacheDuration7Day, 7 * 24 * time.Hour},
		{"CacheDuration30Day", CacheDuration30Day, 30 * 24 * time.Hour},
		{"SessionDuration", SessionDuration, 24 * time.Hour},
		{"TokenDuration", TokenDuration, 7 * 24 * time.Hour},
		{"LockDuration", LockDuration, 30 * time.Second},
		{"RateLimitWindow", RateLimitWindow, 1 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.duration != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, tt.duration)
			}
		})
	}
}

func TestCacheKeyPrefix(t *testing.T) {
	// Test with prefix
	cache := &Cache{prefix: "myapp"}
	key := cache.key("test:key")
	expected := "myapp:test:key"
	if key != expected {
		t.Errorf("expected %s, got %s", expected, key)
	}

	// Test without prefix
	cacheNoPrefix := &Cache{prefix: ""}
	keyNoPrefix := cacheNoPrefix.key("test:key")
	expectedNoPrefix := "test:key"
	if keyNoPrefix != expectedNoPrefix {
		t.Errorf("expected %s, got %s", expectedNoPrefix, keyNoPrefix)
	}
}
