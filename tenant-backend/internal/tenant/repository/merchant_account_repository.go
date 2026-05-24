package repository

import (
	"context"
	"fmt"
	"time"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/crypto"
	"live-commerce-tenant/pkg/database"

	"github.com/google/uuid"
)

// MerchantAccountRepository handles merchant account data operations
// Requirements 1.1, 1.4, 1.5, 1.6: Multi-merchant account management with CRUD operations
type MerchantAccountRepository struct {
	db        *database.PostgresPool
	encryptor *crypto.Encryptor
}

// NewMerchantAccountRepository creates a new MerchantAccountRepository
func NewMerchantAccountRepository(db *database.PostgresPool, encryptionKey string) (*MerchantAccountRepository, error) {
	encryptor, err := crypto.NewEncryptor(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}
	return &MerchantAccountRepository{db: db, encryptor: encryptor}, nil
}

// getSchemaName returns the schema name for a tenant
// Note: If tenantID already starts with "tenant_", use it directly
func (r *MerchantAccountRepository) getSchemaName(tenantID string) string {
	if len(tenantID) > 7 && tenantID[:7] == "tenant_" {
		return tenantID
	}
	return database.GetSchemaName(tenantID)
}

// encryptSensitiveFields encrypts sensitive fields before storage
// Requirements 9.1, 9.3: Encrypt sensitive data using AES-256
func (r *MerchantAccountRepository) encryptSensitiveFields(account *models.WechatMerchantAccount) error {
	var err error
	if account.APIKey != "" {
		account.APIKey, err = r.encryptor.Encrypt(account.APIKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt api_key: %w", err)
		}
	}
	if account.APIKeyV3 != "" {
		account.APIKeyV3, err = r.encryptor.Encrypt(account.APIKeyV3)
		if err != nil {
			return fmt.Errorf("failed to encrypt api_key_v3: %w", err)
		}
	}
	if account.PrivateKey != "" {
		account.PrivateKey, err = r.encryptor.Encrypt(account.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt private_key: %w", err)
		}
	}
	if account.Certificate != "" {
		account.Certificate, err = r.encryptor.Encrypt(account.Certificate)
		if err != nil {
			return fmt.Errorf("failed to encrypt certificate: %w", err)
		}
	}
	if account.PlatformPublicKey != "" {
		account.PlatformPublicKey, err = r.encryptor.Encrypt(account.PlatformPublicKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt platform_public_key: %w", err)
		}
	}
	return nil
}

// decryptSensitiveFields decrypts sensitive fields after retrieval
func (r *MerchantAccountRepository) decryptSensitiveFields(account *models.WechatMerchantAccount) error {
	var err error
	if account.APIKey != "" {
		account.APIKey, err = r.encryptor.Decrypt(account.APIKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt api_key: %w", err)
		}
	}
	if account.APIKeyV3 != "" {
		account.APIKeyV3, err = r.encryptor.Decrypt(account.APIKeyV3)
		if err != nil {
			return fmt.Errorf("failed to decrypt api_key_v3: %w", err)
		}
	}
	if account.PrivateKey != "" {
		account.PrivateKey, err = r.encryptor.Decrypt(account.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt private_key: %w", err)
		}
	}
	if account.Certificate != "" {
		account.Certificate, err = r.encryptor.Decrypt(account.Certificate)
		if err != nil {
			return fmt.Errorf("failed to decrypt certificate: %w", err)
		}
	}
	if account.PlatformPublicKey != "" {
		account.PlatformPublicKey, err = r.encryptor.Decrypt(account.PlatformPublicKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt platform_public_key: %w", err)
		}
	}
	return nil
}

// Create creates a new merchant account
// Requirements 1.1: Support storing multiple merchant accounts per tenant
func (r *MerchantAccountRepository) Create(ctx context.Context, tenantID string, account *models.WechatMerchantAccount) error {
	if account.ID == "" {
		account.ID = uuid.New().String()
	}
	account.CreatedAt = time.Now()
	account.UpdatedAt = time.Now()
	account.IsDeleted = false

	// Clone account to avoid modifying the original
	encryptedAccount := *account
	if err := r.encryptSensitiveFields(&encryptedAccount); err != nil {
		return err
	}

	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		INSERT INTO %s.wechat_merchant_accounts (
			id, name, app_id, mch_id, api_key, api_key_v3, serial_no,
			private_key, certificate, platform_public_key, platform_serial_no,
			notify_url, weight, enabled, is_deleted, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`, schemaName)

	_, err := r.db.Pool().Exec(ctx, query,
		encryptedAccount.ID, encryptedAccount.Name, encryptedAccount.AppID, encryptedAccount.MchID,
		encryptedAccount.APIKey, encryptedAccount.APIKeyV3, encryptedAccount.SerialNo,
		encryptedAccount.PrivateKey, encryptedAccount.Certificate,
		encryptedAccount.PlatformPublicKey, encryptedAccount.PlatformSerialNo,
		encryptedAccount.NotifyURL, encryptedAccount.Weight, encryptedAccount.Enabled,
		encryptedAccount.IsDeleted, encryptedAccount.CreatedAt, encryptedAccount.UpdatedAt,
	)
	return err
}

// Update updates an existing merchant account
// Requirements 1.3: Update merchant account
func (r *MerchantAccountRepository) Update(ctx context.Context, tenantID string, account *models.WechatMerchantAccount) error {
	account.UpdatedAt = time.Now()

	// Clone account to avoid modifying the original
	encryptedAccount := *account
	if err := r.encryptSensitiveFields(&encryptedAccount); err != nil {
		return err
	}

	// Log update attempt (debug)
	fmt.Printf("Updating merchant account: %s, ID: %s\n", account.Name, account.ID)

	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.wechat_merchant_accounts SET
			name = $1, app_id = $2, mch_id = $3, api_key = $4, api_key_v3 = $5, serial_no = $6,
			private_key = $7, certificate = $8, platform_public_key = $9, platform_serial_no = $10,
			notify_url = $11, weight = $12, enabled = $13, updated_at = $14
		WHERE id = $15 AND is_deleted = false
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, query,
		encryptedAccount.Name, encryptedAccount.AppID, encryptedAccount.MchID, encryptedAccount.APIKey,
		encryptedAccount.APIKeyV3, encryptedAccount.SerialNo, encryptedAccount.PrivateKey,
		encryptedAccount.Certificate, encryptedAccount.PlatformPublicKey, encryptedAccount.PlatformSerialNo,
		encryptedAccount.NotifyURL, encryptedAccount.Weight, encryptedAccount.Enabled,
		encryptedAccount.UpdatedAt, encryptedAccount.ID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("merchant account not found or already deleted")
	}
	return nil
}

// Delete soft-deletes a merchant account
// Requirements 1.4, 9.4: Soft delete to preserve payment history references
func (r *MerchantAccountRepository) Delete(ctx context.Context, tenantID, id string) error {
	now := time.Now()
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.wechat_merchant_accounts SET
			is_deleted = true, deleted_at = $1, updated_at = $2
		WHERE id = $3 AND is_deleted = false
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, query, now, now, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("merchant account not found or already deleted")
	}
	return nil
}

// GetByID gets a merchant account by ID
func (r *MerchantAccountRepository) GetByID(ctx context.Context, tenantID, id string) (*models.WechatMerchantAccount, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, app_id, mch_id, api_key, COALESCE(api_key_v3, ''), COALESCE(serial_no, ''),
			COALESCE(private_key, ''), COALESCE(certificate, ''), COALESCE(platform_public_key, ''),
			COALESCE(platform_serial_no, ''), COALESCE(notify_url, ''),
			weight, enabled, is_deleted, created_at, updated_at, deleted_at
		FROM %s.wechat_merchant_accounts
		WHERE id = $1 AND is_deleted = false
	`, schemaName)

	account := &models.WechatMerchantAccount{}
	err := r.db.Pool().QueryRow(ctx, query, id).Scan(
		&account.ID, &account.Name, &account.AppID, &account.MchID,
		&account.APIKey, &account.APIKeyV3, &account.SerialNo,
		&account.PrivateKey, &account.Certificate, &account.PlatformPublicKey,
		&account.PlatformSerialNo, &account.NotifyURL,
		&account.Weight, &account.Enabled, &account.IsDeleted,
		&account.CreatedAt, &account.UpdatedAt, &account.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := r.decryptSensitiveFields(account); err != nil {
		return nil, err
	}

	return account, nil
}

// GetByMchID gets a merchant account by WeChat merchant ID
// Requirements 4.1: Identify merchant account by mch_id in callback
func (r *MerchantAccountRepository) GetByMchID(ctx context.Context, tenantID, mchID string) (*models.WechatMerchantAccount, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, app_id, mch_id, api_key, COALESCE(api_key_v3, ''), COALESCE(serial_no, ''),
			COALESCE(private_key, ''), COALESCE(certificate, ''), COALESCE(platform_public_key, ''),
			COALESCE(platform_serial_no, ''), COALESCE(notify_url, ''),
			weight, enabled, is_deleted, created_at, updated_at, deleted_at
		FROM %s.wechat_merchant_accounts
		WHERE mch_id = $1 AND is_deleted = false
	`, schemaName)

	account := &models.WechatMerchantAccount{}
	err := r.db.Pool().QueryRow(ctx, query, mchID).Scan(
		&account.ID, &account.Name, &account.AppID, &account.MchID,
		&account.APIKey, &account.APIKeyV3, &account.SerialNo,
		&account.PrivateKey, &account.Certificate, &account.PlatformPublicKey,
		&account.PlatformSerialNo, &account.NotifyURL,
		&account.Weight, &account.Enabled, &account.IsDeleted,
		&account.CreatedAt, &account.UpdatedAt, &account.DeletedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := r.decryptSensitiveFields(account); err != nil {
		return nil, err
	}

	return account, nil
}

// List returns all non-deleted merchant accounts
// Requirements 1.6: Return only non-deleted accounts
func (r *MerchantAccountRepository) List(ctx context.Context, tenantID string) ([]*models.WechatMerchantAccount, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, app_id, mch_id, api_key, COALESCE(api_key_v3, ''), COALESCE(serial_no, ''),
			COALESCE(private_key, ''), COALESCE(certificate, ''), COALESCE(platform_public_key, ''),
			COALESCE(platform_serial_no, ''), COALESCE(notify_url, ''),
			weight, enabled, is_deleted, created_at, updated_at, deleted_at
		FROM %s.wechat_merchant_accounts
		WHERE is_deleted = false
		ORDER BY created_at DESC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.WechatMerchantAccount
	for rows.Next() {
		account := &models.WechatMerchantAccount{}
		err := rows.Scan(
			&account.ID, &account.Name, &account.AppID, &account.MchID,
			&account.APIKey, &account.APIKeyV3, &account.SerialNo,
			&account.PrivateKey, &account.Certificate, &account.PlatformPublicKey,
			&account.PlatformSerialNo, &account.NotifyURL,
			&account.Weight, &account.Enabled, &account.IsDeleted,
			&account.CreatedAt, &account.UpdatedAt, &account.DeletedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := r.decryptSensitiveFields(account); err != nil {
			return nil, err
		}

		accounts = append(accounts, account)
	}

	return accounts, nil
}

// ListEnabled returns all enabled, non-deleted merchant accounts
// Requirements 2.5: Only consider enabled merchant accounts in selection pool
func (r *MerchantAccountRepository) ListEnabled(ctx context.Context, tenantID string) ([]*models.WechatMerchantAccount, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT id, name, app_id, mch_id, api_key, COALESCE(api_key_v3, ''), COALESCE(serial_no, ''),
			COALESCE(private_key, ''), COALESCE(certificate, ''), COALESCE(platform_public_key, ''),
			COALESCE(platform_serial_no, ''), COALESCE(notify_url, ''),
			weight, enabled, is_deleted, created_at, updated_at, deleted_at
		FROM %s.wechat_merchant_accounts
		WHERE is_deleted = false AND enabled = true
		ORDER BY weight DESC, created_at ASC
	`, schemaName)

	rows, err := r.db.Pool().Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []*models.WechatMerchantAccount
	for rows.Next() {
		account := &models.WechatMerchantAccount{}
		err := rows.Scan(
			&account.ID, &account.Name, &account.AppID, &account.MchID,
			&account.APIKey, &account.APIKeyV3, &account.SerialNo,
			&account.PrivateKey, &account.Certificate, &account.PlatformPublicKey,
			&account.PlatformSerialNo, &account.NotifyURL,
			&account.Weight, &account.Enabled, &account.IsDeleted,
			&account.CreatedAt, &account.UpdatedAt, &account.DeletedAt,
		)
		if err != nil {
			return nil, err
		}

		if err := r.decryptSensitiveFields(account); err != nil {
			return nil, err
		}

		accounts = append(accounts, account)
	}

	return accounts, nil
}

// SetEnabled enables or disables a merchant account
// Requirements 1.5: Support enabling or disabling individual merchant accounts
func (r *MerchantAccountRepository) SetEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		UPDATE %s.wechat_merchant_accounts SET
			enabled = $1, updated_at = $2
		WHERE id = $3 AND is_deleted = false
	`, schemaName)

	result, err := r.db.Pool().Exec(ctx, query, enabled, time.Now(), id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("merchant account not found or already deleted")
	}
	return nil
}

// Count returns the count of non-deleted merchant accounts
func (r *MerchantAccountRepository) Count(ctx context.Context, tenantID string) (int, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.wechat_merchant_accounts WHERE is_deleted = false
	`, schemaName)

	var count int
	err := r.db.Pool().QueryRow(ctx, query).Scan(&count)
	return count, err
}

// CountEnabled returns the count of enabled, non-deleted merchant accounts
func (r *MerchantAccountRepository) CountEnabled(ctx context.Context, tenantID string) (int, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s.wechat_merchant_accounts WHERE is_deleted = false AND enabled = true
	`, schemaName)

	var count int
	err := r.db.Pool().QueryRow(ctx, query).Scan(&count)
	return count, err
}

// ExistsByMchID checks if a merchant account with the given mch_id exists (non-deleted)
func (r *MerchantAccountRepository) ExistsByMchID(ctx context.Context, tenantID, mchID string) (bool, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT EXISTS(SELECT 1 FROM %s.wechat_merchant_accounts WHERE mch_id = $1 AND is_deleted = false)
	`, schemaName)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, mchID).Scan(&exists)
	return exists, err
}

// ExistsByMchIDExcluding checks if a merchant account with the given mch_id exists, excluding a specific ID
func (r *MerchantAccountRepository) ExistsByMchIDExcluding(ctx context.Context, tenantID, mchID, excludeID string) (bool, error) {
	schemaName := r.getSchemaName(tenantID)
	query := fmt.Sprintf(`
		SELECT EXISTS(SELECT 1 FROM %s.wechat_merchant_accounts WHERE mch_id = $1 AND id != $2 AND is_deleted = false)
	`, schemaName)

	var exists bool
	err := r.db.Pool().QueryRow(ctx, query, mchID, excludeID).Scan(&exists)
	return exists, err
}
