package repository

import (
	"context"
	"fmt"

	"live-commerce-tenant/internal/tenant/models"
	"live-commerce-tenant/pkg/crypto"
	"live-commerce-tenant/pkg/database"
)

// HuifuMerchantAccountRepository handles database operations for Huifu merchant accounts
type HuifuMerchantAccountRepository struct {
	db        *database.PostgresPool
	encryptor *crypto.Encryptor
}

// NewHuifuMerchantAccountRepository creates a new HuifuMerchantAccountRepository
func NewHuifuMerchantAccountRepository(db *database.PostgresPool, encryptionKey string) (*HuifuMerchantAccountRepository, error) {
	encryptor, err := crypto.NewEncryptor(encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create encryptor: %w", err)
	}
	return &HuifuMerchantAccountRepository{db: db, encryptor: encryptor}, nil
}

// encryptSensitiveFields encrypts sensitive fields before storage
func (r *HuifuMerchantAccountRepository) encryptSensitiveFields(account *models.HuifuMerchantAccount) error {
	var err error
	if account.PrivateKey != "" {
		account.PrivateKey, err = r.encryptor.Encrypt(account.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt private_key: %w", err)
		}
	}
	if account.PublicKey != "" {
		account.PublicKey, err = r.encryptor.Encrypt(account.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to encrypt public_key: %w", err)
		}
	}
	return nil
}

// decryptSensitiveFields decrypts sensitive fields after retrieval
func (r *HuifuMerchantAccountRepository) decryptSensitiveFields(account *models.HuifuMerchantAccount) error {
	var err error
	if account.PrivateKey != "" {
		account.PrivateKey, err = r.encryptor.Decrypt(account.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt private_key: %w", err)
		}
	}
	if account.PublicKey != "" {
		account.PublicKey, err = r.encryptor.Decrypt(account.PublicKey)
		if err != nil {
			return fmt.Errorf("failed to decrypt public_key: %w", err)
		}
	}
	return nil
}

// Create creates a new merchant account
func (r *HuifuMerchantAccountRepository) Create(ctx context.Context, tenantID string, account *models.HuifuMerchantAccount) error {
	schema := database.GetSchemaName(tenantID)
	// Clone account to avoid modifying the original
	encryptedAccount := *account
	if err := r.encryptSensitiveFields(&encryptedAccount); err != nil {
		return err
	}

	// Create table if not exists (Auto-migration)
	if err := r.db.GetGormDB().Table(schema + "." + account.TableName()).AutoMigrate(&models.HuifuMerchantAccount{}); err != nil {
		return fmt.Errorf("failed to migrate table: %w", err)
	}

	return r.db.GetGormDB().Table(schema + "." + account.TableName()).Create(&encryptedAccount).Error
}

// Update updates an existing merchant account
func (r *HuifuMerchantAccountRepository) Update(ctx context.Context, tenantID string, account *models.HuifuMerchantAccount) error {
	schema := database.GetSchemaName(tenantID)
	// Clone account
	encryptedAccount := *account
	if err := r.encryptSensitiveFields(&encryptedAccount); err != nil {
		return err
	}
	return r.db.GetGormDB().Table(schema + "." + account.TableName()).Save(&encryptedAccount).Error
}

// Delete soft-deletes a merchant account
func (r *HuifuMerchantAccountRepository) Delete(ctx context.Context, tenantID, id string) error {
	schema := database.GetSchemaName(tenantID)
	return r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").Where("id = ?", id).Update("is_deleted", true).Error
}

// GetByID gets a merchant account by ID
func (r *HuifuMerchantAccountRepository) GetByID(ctx context.Context, tenantID, id string) (*models.HuifuMerchantAccount, error) {
	schema := database.GetSchemaName(tenantID)
	var account models.HuifuMerchantAccount
	err := r.db.GetGormDB().Table(schema+"."+account.TableName()).Where("id = ? AND is_deleted = ?", id, false).First(&account).Error
	if err != nil {
		return nil, err
	}
	if err := r.decryptSensitiveFields(&account); err != nil {
		return nil, err
	}
	return &account, nil
}

// GetByHuifuID gets a merchant account by Huifu ID (MerId)
func (r *HuifuMerchantAccountRepository) GetByHuifuID(ctx context.Context, tenantID, huifuID string) (*models.HuifuMerchantAccount, error) {
	schema := database.GetSchemaName(tenantID)
	var account models.HuifuMerchantAccount
	err := r.db.GetGormDB().Table(schema+"."+account.TableName()).Where("huifu_id = ? AND is_deleted = ?", huifuID, false).First(&account).Error
	if err != nil {
		return nil, err
	}
	if err := r.decryptSensitiveFields(&account); err != nil {
		return nil, err
	}
	return &account, nil
}

// ExistsByHuifuID checks if a merchant account exists with the given Huifu ID
func (r *HuifuMerchantAccountRepository) ExistsByHuifuID(ctx context.Context, tenantID, huifuID string) (bool, error) {
	schema := database.GetSchemaName(tenantID)
	var count int64
	err := r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").Where("huifu_id = ? AND is_deleted = ?", huifuID, false).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// List lists all non-deleted merchant accounts
func (r *HuifuMerchantAccountRepository) List(ctx context.Context, tenantID string) ([]*models.HuifuMerchantAccount, error) {
	schema := database.GetSchemaName(tenantID)
	var accounts []*models.HuifuMerchantAccount
	err := r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").
		Where("is_deleted = ?", false).
		Order("weight desc, created_at desc").
		Find(&accounts).Error
	if err != nil {
		// If table doesn't exist, return empty list
		if database.IsTableNotExistError(err) {
			return []*models.HuifuMerchantAccount{}, nil
		}
		return nil, err
	}

	for _, acc := range accounts {
		if err := r.decryptSensitiveFields(acc); err != nil {
			return nil, err
		}
	}

	return accounts, nil
}

// ListEnabled lists all enabled non-deleted merchant accounts
func (r *HuifuMerchantAccountRepository) ListEnabled(ctx context.Context, tenantID string) ([]*models.HuifuMerchantAccount, error) {
	schema := database.GetSchemaName(tenantID)
	var accounts []*models.HuifuMerchantAccount
	err := r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").
		Where("enabled = ? AND is_deleted = ?", true, false).
		Order("weight desc, created_at desc").
		Find(&accounts).Error
	if err != nil {
		// If table doesn't exist, return empty list
		if database.IsTableNotExistError(err) {
			return []*models.HuifuMerchantAccount{}, nil
		}
		return nil, err
	}

	for _, acc := range accounts {
		if err := r.decryptSensitiveFields(acc); err != nil {
			return nil, err
		}
	}

	return accounts, nil
}

// SetEnabled enables or disables a merchant account
func (r *HuifuMerchantAccountRepository) SetEnabled(ctx context.Context, tenantID, id string, enabled bool) error {
	schema := database.GetSchemaName(tenantID)
	return r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").Where("id = ?", id).Update("enabled", enabled).Error
}

// Count returns the count of non-deleted merchant accounts
func (r *HuifuMerchantAccountRepository) Count(ctx context.Context, tenantID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	var count int64
	err := r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").Where("is_deleted = ?", false).Count(&count).Error
	if err != nil {
		if database.IsTableNotExistError(err) {
			return 0, nil
		}
		return 0, err
	}
	return int(count), nil
}

// CountEnabled returns the count of enabled merchant accounts
func (r *HuifuMerchantAccountRepository) CountEnabled(ctx context.Context, tenantID string) (int, error) {
	schema := database.GetSchemaName(tenantID)
	var count int64
	err := r.db.GetGormDB().Table(schema+"."+"huifu_merchant_accounts").Where("enabled = ? AND is_deleted = ?", true, false).Count(&count).Error
	if err != nil {
		if database.IsTableNotExistError(err) {
			return 0, nil
		}
		return 0, err
	}
	return int(count), nil
}
