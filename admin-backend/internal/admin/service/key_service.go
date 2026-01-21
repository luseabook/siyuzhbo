package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"live-commerce-admin/api/models"
	"live-commerce-admin/internal/admin/repository"
	"live-commerce-admin/pkg/database"
	"live-commerce-admin/pkg/logger"
)

var (
	ErrKeyNotFound           = errors.New("key not found")
	ErrKeyAlreadyExists      = errors.New("key already exists")
	ErrInvalidKeyType        = errors.New("invalid key type")
	ErrEncryptionFailed      = errors.New("encryption failed")
	ErrDecryptionFailed      = errors.New("decryption failed")
	ErrTenantPushDisabled    = errors.New("tenant push permission is disabled")
	ErrTenantNotActive       = errors.New("tenant is not active")
	ErrInsufficientTraffic   = errors.New("insufficient traffic quota")
	ErrInsufficientBalance   = errors.New("insufficient prepaid balance")
	ErrLiveConfigNotFound    = errors.New("live configuration not found")
)

// KeyService handles system key management operations
type KeyService struct {
	db            *database.PostgresPool
	keyRepo       *repository.KeyRepository
	pushURLRepo   *repository.PushURLRepository
	tenantRepo    *repository.TenantRepository
	trafficRepo   *repository.TrafficRepository
	log           *logger.Logger
	encryptionKey []byte // 32 bytes for AES-256
}

// NewKeyService creates a new KeyService
func NewKeyService(db *database.PostgresPool, log *logger.Logger, encryptionKey string) *KeyService {
	// Derive a 32-byte key from the provided key using MD5 hash (for simplicity)
	// In production, use a proper key derivation function like PBKDF2 or Argon2
	hash := md5.Sum([]byte(encryptionKey))
	key := append(hash[:], hash[:]...) // 32 bytes

	return &KeyService{
		db:            db,
		keyRepo:       repository.NewKeyRepository(db),
		pushURLRepo:   repository.NewPushURLRepository(db),
		tenantRepo:    repository.NewTenantRepository(db),
		trafficRepo:   repository.NewTrafficRepository(db),
		log:           log,
		encryptionKey: key,
	}
}

// encrypt encrypts a plaintext string using AES-256-GCM
func (s *KeyService) encrypt(plaintext string) (string, error) {
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// decrypt decrypts a ciphertext string using AES-256-GCM
func (s *KeyService) decrypt(ciphertext string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertextBytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertextBytes, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt: %w", err)
	}

	return string(plaintext), nil
}

// StoreKey stores a new system key with encryption
func (s *KeyService) StoreKey(ctx context.Context, req *models.CreateKeyRequest) (*models.SystemKey, error) {
	// Encrypt the key value
	encryptedValue, err := s.encrypt(req.KeyValue)
	if err != nil {
		s.log.Error("Failed to encrypt key value", "error", err)
		return nil, ErrEncryptionFailed
	}

	key := &models.SystemKey{
		KeyType:     req.KeyType,
		KeyName:     req.KeyName,
		KeyValue:    encryptedValue,
		Description: req.Description,
		IsActive:    true,
	}

	if err := s.keyRepo.Create(ctx, key); err != nil {
		if err == repository.ErrKeyAlreadyExists {
			return nil, ErrKeyAlreadyExists
		}
		return nil, err
	}

	s.log.Info("Key stored", "key_type", key.KeyType, "key_name", key.KeyName)
	return key, nil
}

// GetKey gets a system key by ID (without decrypted value)
func (s *KeyService) GetKey(ctx context.Context, id string) (*models.SystemKey, error) {
	key, err := s.keyRepo.GetByID(ctx, id)
	if err != nil {
		if err == repository.ErrKeyNotFound {
			return nil, ErrKeyNotFound
		}
		return nil, err
	}
	// Clear the encrypted value for security
	key.KeyValue = ""
	return key, nil
}

// GetKeyWithValue gets a system key with decrypted value (internal use only)
func (s *KeyService) GetKeyWithValue(ctx context.Context, keyType, keyName string) (*models.SystemKeyWithValue, error) {
	key, err := s.keyRepo.GetByTypeAndName(ctx, keyType, keyName)
	if err != nil {
		if err == repository.ErrKeyNotFound {
			return nil, ErrKeyNotFound
		}
		return nil, err
	}

	// Decrypt the value
	decryptedValue, err := s.decrypt(key.KeyValue)
	if err != nil {
		s.log.Error("Failed to decrypt key value", "error", err)
		return nil, ErrDecryptionFailed
	}

	return &models.SystemKeyWithValue{
		SystemKey:      *key,
		DecryptedValue: decryptedValue,
	}, nil
}

// UpdateKey updates a system key
func (s *KeyService) UpdateKey(ctx context.Context, id string, req *models.UpdateKeyRequest) (*models.SystemKey, error) {
	// If updating the key value, encrypt it
	if req.KeyValue != "" {
		encryptedValue, err := s.encrypt(req.KeyValue)
		if err != nil {
			s.log.Error("Failed to encrypt key value", "error", err)
			return nil, ErrEncryptionFailed
		}
		req.KeyValue = encryptedValue
	}

	key, err := s.keyRepo.Update(ctx, id, req)
	if err != nil {
		if err == repository.ErrKeyNotFound {
			return nil, ErrKeyNotFound
		}
		return nil, err
	}

	// Clear the encrypted value for security
	key.KeyValue = ""
	s.log.Info("Key updated", "key_id", id)
	return key, nil
}

// DeleteKey deletes a system key
func (s *KeyService) DeleteKey(ctx context.Context, id string) error {
	if err := s.keyRepo.Delete(ctx, id); err != nil {
		if err == repository.ErrKeyNotFound {
			return ErrKeyNotFound
		}
		return err
	}
	s.log.Info("Key deleted", "key_id", id)
	return nil
}

// ListKeys lists system keys with pagination
func (s *KeyService) ListKeys(ctx context.Context, keyType string, page, perPage int) (*models.KeyListResponse, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	return s.keyRepo.List(ctx, keyType, page, perPage)
}

// GetAliyunLiveConfig gets the Aliyun Live configuration
// First tries to read from admin.system_configs (LIVE category), then falls back to system_keys
func (s *KeyService) GetAliyunLiveConfig(ctx context.Context) (*models.AliyunLiveConfig, error) {
	config := &models.AliyunLiveConfig{
		AuthExpire: 1800, // Default 30 minutes
		AppName:    "live",
	}

	// Try to read from system_configs table first (LIVE category)
	// 同时读取 is_encrypted 字段，以便对加密的值进行解密
	query := `SELECT key, value, is_encrypted FROM admin.system_configs WHERE category = 'LIVE'`
	rows, err := s.db.Pool().Query(ctx, query)
	if err == nil {
		defer rows.Close()
		foundConfig := false
		for rows.Next() {
			var key, value string
			var isEncrypted bool
			if err := rows.Scan(&key, &value, &isEncrypted); err != nil {
				continue
			}
			// 如果值被加密，先解密
			if isEncrypted && value != "" {
				decryptedValue, err := s.decrypt(value)
				if err != nil {
					s.log.Warn("Failed to decrypt config value", "key", key, "error", err)
					// 解密失败，使用原值（可能是明文）
				} else {
					value = decryptedValue
				}
			}
			foundConfig = true
			switch key {
			case "push_domain":
				config.PushDomain = value
			case "pull_domain":
				config.PlayDomain = value
			case "app_name":
				if value != "" {
					config.AppName = value
				}
			case "push_auth_key":
				config.AuthKey = value
			case "pull_auth_key":
				config.PlayAuthKey = value
			case "auth_expire_time":
				if value != "" {
					if expire, err := strconv.Atoi(value); err == nil {
						config.AuthExpire = expire
					}
				}
			}
		}
		if foundConfig && config.PushDomain != "" && config.AuthKey != "" {
			s.log.Info("Loaded live config from system_configs", "push_domain", config.PushDomain)
			return config, nil
		}
	}

	// Fall back to system_keys table
	keys, err := s.keyRepo.GetByType(ctx, "aliyun_live")
	if err != nil {
		return nil, err
	}

	for _, key := range keys {
		decryptedValue, err := s.decrypt(key.KeyValue)
		if err != nil {
			s.log.Warn("Failed to decrypt key", "key_name", key.KeyName, "error", err)
			continue
		}

		switch key.KeyName {
		case "push_domain":
			config.PushDomain = decryptedValue
		case "play_domain":
			config.PlayDomain = decryptedValue
		case "app_name":
			config.AppName = decryptedValue
		case "auth_key":
			config.AuthKey = decryptedValue
		}
	}

	return config, nil
}

// SetAliyunLiveConfig sets the Aliyun Live configuration
func (s *KeyService) SetAliyunLiveConfig(ctx context.Context, config *models.AliyunLiveConfig) error {
	keys := []struct {
		name  string
		value string
	}{
		{"push_domain", config.PushDomain},
		{"play_domain", config.PlayDomain},
		{"app_name", config.AppName},
		{"auth_key", config.AuthKey},
	}

	for _, k := range keys {
		if k.value == "" {
			continue
		}

		encryptedValue, err := s.encrypt(k.value)
		if err != nil {
			return fmt.Errorf("failed to encrypt %s: %w", k.name, err)
		}

		key := &models.SystemKey{
			KeyType:  "aliyun_live",
			KeyName:  k.name,
			KeyValue: encryptedValue,
			IsActive: true,
		}

		if err := s.keyRepo.UpsertByTypeAndName(ctx, key); err != nil {
			return fmt.Errorf("failed to save %s: %w", k.name, err)
		}
	}

	s.log.Info("Aliyun Live config updated")
	return nil
}

// generateAliyunAuthKey generates the authentication key for Aliyun Live push URL
// Format: md5(URI-Timestamp-rand-uid-PrivateKey)
// 阿里云A方式鉴权：rand和uid默认都是0
func generateAliyunAuthKey(uri string, timestamp int64, authKey string) string {
	// 阿里云默认 rand 和 uid 都是 0
	randStr := "0"
	uid := "0"

	// Create the string to hash
	hashStr := fmt.Sprintf("%s-%d-%s-%s-%s", uri, timestamp, randStr, uid, authKey)
	hash := md5.Sum([]byte(hashStr))
	hashHex := hex.EncodeToString(hash[:])

	// Return auth string format: timestamp-rand-uid-md5hash
	return fmt.Sprintf("%d-%s-%s-%s", timestamp, randStr, uid, hashHex)
}

// GeneratePushURL generates a push URL for a tenant's live room
func (s *KeyService) GeneratePushURL(ctx context.Context, req *models.GeneratePushURLRequest) (*models.GeneratePushURLResponse, error) {
	// 1. Check tenant push permission
	perm, err := s.pushURLRepo.GetTenantPushPermission(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check push permission: %w", err)
	}
	if !perm.IsEnabled {
		return nil, ErrTenantPushDisabled
	}

	// 2. Check tenant status
	tenant, err := s.tenantRepo.GetByID(ctx, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get tenant: %w", err)
	}
	if tenant.Status != "active" {
		return nil, ErrTenantNotActive
	}

	// 3. Check traffic quota
	trafficAlloc, err := s.trafficRepo.GetTenantTrafficAllocation(ctx, req.TenantID)
	if err != nil {
		s.log.Warn("Failed to get tenant traffic", "tenant_id", req.TenantID, "error", err)
	} else {
		remaining := trafficAlloc.Amount - trafficAlloc.Used
		if remaining <= 0 {
			return nil, ErrInsufficientTraffic
		}
	}

	// 4. Check prepaid balance
	prepaidBalance, err := s.trafficRepo.GetTenantPrepaidBalance(ctx, req.TenantID)
	if err != nil {
		s.log.Warn("Failed to get prepaid balance", "tenant_id", req.TenantID, "error", err)
	} else if prepaidBalance.Balance <= 0 {
		return nil, ErrInsufficientBalance
	}

	// 5. Get Aliyun Live config
	config, err := s.GetAliyunLiveConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get live config: %w", err)
	}
	if config.PushDomain == "" || config.AuthKey == "" {
		return nil, ErrLiveConfigNotFound
	}

	// 6. Generate stream name with tenant and room ID
	streamName := fmt.Sprintf("%s_%s", req.TenantID, req.RoomID)

	// 7. Calculate expiration time (default 30 minutes)
	expireSeconds := config.AuthExpire
	if expireSeconds <= 0 {
		expireSeconds = 1800
	}
	expireTime := time.Now().Add(time.Duration(expireSeconds) * time.Second)
	timestamp := expireTime.Unix()

	// 8. Generate push URL with authentication
	// URI format: /AppName/StreamName
	uri := fmt.Sprintf("/%s/%s", config.AppName, streamName)
	authString := generateAliyunAuthKey(uri, timestamp, config.AuthKey)

	// Push URL format: rtmp://PushDomain/AppName/StreamName?auth_key=timestamp-rand-uid-md5hash
	pushURL := fmt.Sprintf("rtmp://%s/%s/%s?auth_key=%s",
		config.PushDomain, config.AppName, streamName, authString)

	// Play URL format: https://PlayDomain/AppName/StreamName.m3u8?auth_key=timestamp-rand-uid-md5hash
	// 使用HTTPS协议，需要在阿里云播放域名配置SSL证书
	// 使用播放域名的鉴权KEY（如果配置了的话，否则使用推流域名的KEY）
	playAuthKey := config.PlayAuthKey
	if playAuthKey == "" {
		playAuthKey = config.AuthKey
		s.log.Warn("PlayAuthKey is empty, using AuthKey for play URL")
	}
	s.log.Info("Generating play URL", "play_auth_key", playAuthKey, "play_domain", config.PlayDomain)
	// 阿里云HLS鉴权计算：path 需要包含 .m3u8 后缀
	playURI := fmt.Sprintf("/%s/%s.m3u8", config.AppName, streamName)
	playAuthString := generateAliyunAuthKey(playURI, timestamp, playAuthKey)
	s.log.Info("Generated play auth", "uri", playURI, "timestamp", timestamp, "auth_string", playAuthString)
	playURL := fmt.Sprintf("https://%s/%s/%s.m3u8?auth_key=%s",
		config.PlayDomain, config.AppName, streamName, playAuthString)

	// RTS 超低延时播放地址 (artc:// 协议)
	// RTS 鉴权计算：path 不包含后缀，格式为 /AppName/StreamName
	rtsURI := fmt.Sprintf("/%s/%s", config.AppName, streamName)
	rtsAuthString := generateAliyunAuthKey(rtsURI, timestamp, playAuthKey)
	rtsURL := fmt.Sprintf("artc://%s/%s/%s?auth_key=%s",
		config.PlayDomain, config.AppName, streamName, rtsAuthString)

	// 9. Log the push URL generation
	logEntry := &models.PushURLLog{
		TenantID:   req.TenantID,
		RoomID:     req.RoomID,
		PushURL:    pushURL,
		PlayURL:    playURL,
		RtsURL:     rtsURL,
		StreamName: streamName,
		ExpireTime: expireTime,
		Status:     "generated",
	}
	if err := s.pushURLRepo.CreateLog(ctx, logEntry); err != nil {
		s.log.Warn("Failed to create push URL log", "error", err)
	}

	s.log.Info("Push URL generated",
		"tenant_id", req.TenantID,
		"room_id", req.RoomID,
		"stream_name", streamName,
		"expire_time", expireTime)

	return &models.GeneratePushURLResponse{
		PushURL:    pushURL,
		PlayURL:    playURL,
		RtsURL:     rtsURL,
		StreamName: streamName,
		ExpireTime: expireTime,
		ExpireIn:   expireSeconds,
	}, nil
}

// GetPushURLLogs gets push URL logs with filtering
func (s *KeyService) GetPushURLLogs(ctx context.Context, filter *models.PushURLLogFilter) (*models.PushURLLogListResponse, error) {
	return s.pushURLRepo.ListLogs(ctx, filter)
}

// DisableTenantPush disables push permission for a tenant and invalidates all active push URLs
func (s *KeyService) DisableTenantPush(ctx context.Context, tenantID, disabledBy, reason string) error {
	// Disable push permission
	if err := s.pushURLRepo.DisableTenantPush(ctx, tenantID, disabledBy, reason); err != nil {
		return fmt.Errorf("failed to disable push permission: %w", err)
	}

	// Invalidate all active push URLs
	count, err := s.pushURLRepo.InvalidateTenantLogs(ctx, tenantID)
	if err != nil {
		s.log.Warn("Failed to invalidate push URLs", "tenant_id", tenantID, "error", err)
	}

	s.log.Info("Tenant push disabled",
		"tenant_id", tenantID,
		"disabled_by", disabledBy,
		"reason", reason,
		"invalidated_urls", count)

	return nil
}

// EnableTenantPush enables push permission for a tenant
func (s *KeyService) EnableTenantPush(ctx context.Context, tenantID string) error {
	if err := s.pushURLRepo.EnableTenantPush(ctx, tenantID); err != nil {
		return fmt.Errorf("failed to enable push permission: %w", err)
	}

	s.log.Info("Tenant push enabled", "tenant_id", tenantID)
	return nil
}

// GetTenantPushPermission gets tenant push permission status
func (s *KeyService) GetTenantPushPermission(ctx context.Context, tenantID string) (*models.TenantPushPermission, error) {
	return s.pushURLRepo.GetTenantPushPermission(ctx, tenantID)
}

// MarkPushURLAsUsed marks a push URL as used
func (s *KeyService) MarkPushURLAsUsed(ctx context.Context, logID string) error {
	return s.pushURLRepo.MarkLogAsUsed(ctx, logID)
}

// ExpireOldPushURLs expires old push URL logs
func (s *KeyService) ExpireOldPushURLs(ctx context.Context) (int64, error) {
	return s.pushURLRepo.ExpireOldLogs(ctx)
}
