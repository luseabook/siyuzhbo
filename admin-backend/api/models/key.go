package models

import "time"

// SystemKey represents a system key stored in the admin system
type SystemKey struct {
	ID          string    `json:"id"`
	KeyType     string    `json:"key_type"`     // aliyun_live, aliyun_oss, wechat_pay, etc.
	KeyName     string    `json:"key_name"`     // Human-readable name
	KeyValue    string    `json:"-"`            // Encrypted value, hidden from JSON
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SystemKeyWithValue represents a system key with decrypted value (for internal use)
type SystemKeyWithValue struct {
	SystemKey
	DecryptedValue string `json:"value,omitempty"`
}

// CreateKeyRequest represents request to create/store a system key
type CreateKeyRequest struct {
	KeyType     string `json:"key_type" validate:"required"`
	KeyName     string `json:"key_name" validate:"required"`
	KeyValue    string `json:"key_value" validate:"required"`
	Description string `json:"description"`
}

// UpdateKeyRequest represents request to update a system key
type UpdateKeyRequest struct {
	KeyName     string `json:"key_name"`
	KeyValue    string `json:"key_value"`
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

// KeyListResponse represents paginated key list
type KeyListResponse struct {
	Total   int64        `json:"total"`
	Page    int          `json:"page"`
	PerPage int          `json:"per_page"`
	Data    []*SystemKey `json:"data"`
}

// AliyunLiveConfig represents Aliyun Live service configuration
type AliyunLiveConfig struct {
	PushDomain  string `json:"push_domain"`   // Push domain
	PlayDomain  string `json:"play_domain"`   // Play domain
	AppName     string `json:"app_name"`      // Application name
	AuthKey     string `json:"auth_key"`      // Push authentication key
	PlayAuthKey string `json:"play_auth_key"` // Play authentication key (for pull domain)
	AuthExpire  int    `json:"auth_expire"`   // Auth expiration in seconds (default 1800 = 30 minutes)
}

// GeneratePushURLRequest represents request to generate push URL
type GeneratePushURLRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
	RoomID   string `json:"room_id" validate:"required"`
	Token    string `json:"token"`
}

// GeneratePushURLResponse represents push URL generation response
type GeneratePushURLResponse struct {
	PushURL    string    `json:"push_url"`
	PlayURL    string    `json:"play_url"`
	RtsURL     string    `json:"rts_url,omitempty"` // RTS 超低延时播放地址
	StreamName string    `json:"stream_name"`
	ExpireTime time.Time `json:"expire_time"`
	ExpireIn   int       `json:"expire_in"` // Seconds until expiration
}

// PushURLLogFilter represents filter for push URL logs
type PushURLLogFilter struct {
	TenantID  string `query:"tenant_id"`
	RoomID    string `query:"room_id"`
	Status    string `query:"status"`
	StartTime string `query:"start_time"`
	EndTime   string `query:"end_time"`
	Page      int    `query:"page"`
	PerPage   int    `query:"per_page"`
}

// PushURLLogListResponse represents paginated push URL log list
type PushURLLogListResponse struct {
	Total   int64         `json:"total"`
	Page    int           `json:"page"`
	PerPage int           `json:"per_page"`
	Data    []*PushURLLog `json:"data"`
}

// TenantPushPermission represents tenant's push permission status
type TenantPushPermission struct {
	TenantID    string    `json:"tenant_id"`
	IsEnabled   bool      `json:"is_enabled"`
	DisabledAt  *time.Time `json:"disabled_at,omitempty"`
	DisabledBy  string    `json:"disabled_by,omitempty"`
	Reason      string    `json:"reason,omitempty"`
}

// DisablePushRequest represents request to disable tenant push permission
type DisablePushRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
	Reason   string `json:"reason"`
}

// EnablePushRequest represents request to enable tenant push permission
type EnablePushRequest struct {
	TenantID string `json:"tenant_id" validate:"required"`
}
