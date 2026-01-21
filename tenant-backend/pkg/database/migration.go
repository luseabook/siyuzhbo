// Package database provides database migration functionality
// with idempotent migrations and rollback support.
package database

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
)

// MigrationDirection represents the direction of a migration
type MigrationDirection string

const (
	// MigrationUp applies the migration
	MigrationUp MigrationDirection = "up"
	// MigrationDown rolls back the migration
	MigrationDown MigrationDirection = "down"
)

// Migration represents a single database migration
type Migration struct {
	// Version is the migration version (e.g., "001", "002")
	Version string
	// Name is the migration name (e.g., "init_admin_schema")
	Name string
	// UpSQL is the SQL to apply the migration
	UpSQL string
	// DownSQL is the SQL to rollback the migration (optional)
	DownSQL string
	// Checksum is the SHA256 hash of the migration content
	Checksum string
}

// MigrationRecord represents a record of an applied migration
type MigrationRecord struct {
	Version   string
	Name      string
	Checksum  string
	AppliedAt time.Time
}

// MigrationResult represents the result of a migration operation
type MigrationResult struct {
	Version   string
	Name      string
	Direction MigrationDirection
	Success   bool
	Error     error
	Duration  time.Duration
}

// MigrationError represents a migration-specific error
type MigrationError struct {
	Version  string
	Name     string
	Original error
}

func (e *MigrationError) Error() string {
	return fmt.Sprintf("migration %s_%s failed: %v", e.Version, e.Name, e.Original)
}

func (e *MigrationError) Unwrap() error {
	return e.Original
}

// Migrator handles database migrations
type Migrator struct {
	migrations []Migration
	schema     string // Schema for migration tracking table
}

// MigratorConfig represents migrator configuration
type MigratorConfig struct {
	// Schema is the schema for the migration tracking table (default: "public")
	Schema string
}

// DefaultMigratorConfig returns the default migrator configuration
var DefaultMigratorConfig = MigratorConfig{
	Schema: "public",
}

// NewMigrator creates a new migrator
func NewMigrator(config MigratorConfig) *Migrator {
	if config.Schema == "" {
		config.Schema = "public"
	}
	return &Migrator{
		migrations: make([]Migration, 0),
		schema:     config.Schema,
	}
}

// AddMigration adds a migration to the migrator
func (m *Migrator) AddMigration(migration Migration) error {
	if migration.Version == "" {
		return errors.New("migration version is required")
	}
	if migration.Name == "" {
		return errors.New("migration name is required")
	}
	if migration.UpSQL == "" {
		return errors.New("migration UpSQL is required")
	}

	// Calculate checksum if not provided
	if migration.Checksum == "" {
		migration.Checksum = calculateChecksum(migration.UpSQL)
	}

	m.migrations = append(m.migrations, migration)
	return nil
}

// LoadMigrationsFromFS loads migrations from a filesystem
// Migration files should be named: {version}_{name}.sql
// Rollback files should be named: {version}_{name}_down.sql
func (m *Migrator) LoadMigrationsFromFS(fsys fs.FS, dir string) error {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Group files by version
	upFiles := make(map[string]string)
	downFiles := make(map[string]string)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}

		// Parse filename
		baseName := strings.TrimSuffix(name, ".sql")
		if strings.HasSuffix(baseName, "_down") {
			// This is a rollback file
			baseName = strings.TrimSuffix(baseName, "_down")
			downFiles[baseName] = name
		} else {
			upFiles[baseName] = name
		}
	}

	// Create migrations
	for baseName, upFile := range upFiles {
		parts := strings.SplitN(baseName, "_", 2)
		if len(parts) != 2 {
			continue // Skip invalid filenames
		}

		version := parts[0]
		migrationName := parts[1]

		// Read up SQL
		upSQL, err := fs.ReadFile(fsys, path.Join(dir, upFile))
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", upFile, err)
		}

		// Read down SQL if exists
		var downSQL string
		if downFile, ok := downFiles[baseName]; ok {
			downSQLBytes, err := fs.ReadFile(fsys, path.Join(dir, downFile))
			if err != nil {
				return fmt.Errorf("failed to read rollback %s: %w", downFile, err)
			}
			downSQL = string(downSQLBytes)
		}

		migration := Migration{
			Version:  version,
			Name:     migrationName,
			UpSQL:    string(upSQL),
			DownSQL:  downSQL,
			Checksum: calculateChecksum(string(upSQL)),
		}

		if err := m.AddMigration(migration); err != nil {
			return fmt.Errorf("failed to add migration %s: %w", baseName, err)
		}
	}

	// Sort migrations by version
	m.sortMigrations()

	return nil
}

// sortMigrations sorts migrations by version
func (m *Migrator) sortMigrations() {
	sort.Slice(m.migrations, func(i, j int) bool {
		return m.migrations[i].Version < m.migrations[j].Version
	})
}

// Migrations returns all registered migrations
func (m *Migrator) Migrations() []Migration {
	return m.migrations
}

// GetMigration returns a migration by version
func (m *Migrator) GetMigration(version string) (*Migration, error) {
	for i := range m.migrations {
		if m.migrations[i].Version == version {
			return &m.migrations[i], nil
		}
	}
	return nil, fmt.Errorf("migration %s not found", version)
}

// MigrationExecutor executes migrations against a database
type MigrationExecutor interface {
	// EnsureMigrationTable creates the migration tracking table if it doesn't exist
	EnsureMigrationTable(ctx context.Context) error
	// GetAppliedMigrations returns all applied migrations
	GetAppliedMigrations(ctx context.Context) ([]MigrationRecord, error)
	// ApplyMigration applies a single migration
	ApplyMigration(ctx context.Context, migration Migration) error
	// RollbackMigration rolls back a single migration
	RollbackMigration(ctx context.Context, migration Migration) error
	// RecordMigration records a migration as applied
	RecordMigration(ctx context.Context, migration Migration) error
	// RemoveMigrationRecord removes a migration record
	RemoveMigrationRecord(ctx context.Context, version string) error
}

// MigrationPlan represents a plan for applying or rolling back migrations
type MigrationPlan struct {
	Direction  MigrationDirection
	Migrations []Migration
}

// PlanMigrations creates a plan for applying pending migrations
func (m *Migrator) PlanMigrations(applied []MigrationRecord) *MigrationPlan {
	appliedMap := make(map[string]bool)
	for _, record := range applied {
		appliedMap[record.Version] = true
	}

	var pending []Migration
	for _, migration := range m.migrations {
		if !appliedMap[migration.Version] {
			pending = append(pending, migration)
		}
	}

	return &MigrationPlan{
		Direction:  MigrationUp,
		Migrations: pending,
	}
}

// PlanRollback creates a plan for rolling back to a specific version
// If targetVersion is empty, rolls back the last migration
func (m *Migrator) PlanRollback(applied []MigrationRecord, targetVersion string) (*MigrationPlan, error) {
	if len(applied) == 0 {
		return nil, errors.New("no migrations to rollback")
	}

	// Sort applied migrations by version descending
	sort.Slice(applied, func(i, j int) bool {
		return applied[i].Version > applied[j].Version
	})

	var toRollback []Migration
	for _, record := range applied {
		if targetVersion != "" && record.Version <= targetVersion {
			break
		}

		migration, err := m.GetMigration(record.Version)
		if err != nil {
			return nil, fmt.Errorf("migration %s not found in registry", record.Version)
		}

		if migration.DownSQL == "" {
			return nil, fmt.Errorf("migration %s does not support rollback", record.Version)
		}

		toRollback = append(toRollback, *migration)

		// If no target version, only rollback one
		if targetVersion == "" {
			break
		}
	}

	return &MigrationPlan{
		Direction:  MigrationDown,
		Migrations: toRollback,
	}, nil
}

// ValidateMigrations validates that applied migrations match the registered migrations
func (m *Migrator) ValidateMigrations(applied []MigrationRecord) error {
	for _, record := range applied {
		migration, err := m.GetMigration(record.Version)
		if err != nil {
			return fmt.Errorf("applied migration %s not found in registry", record.Version)
		}

		if migration.Checksum != record.Checksum {
			return fmt.Errorf("migration %s checksum mismatch: expected %s, got %s",
				record.Version, migration.Checksum, record.Checksum)
		}
	}
	return nil
}

// IsMigrationIdempotent checks if a migration SQL is idempotent
// by looking for idempotent patterns like IF NOT EXISTS, IF EXISTS, etc.
func IsMigrationIdempotent(sql string) bool {
	upperSQL := strings.ToUpper(sql)

	// Check for idempotent patterns
	idempotentPatterns := []string{
		"IF NOT EXISTS",
		"IF EXISTS",
		"ON CONFLICT",
		"DO NOTHING",
		"DO UPDATE",
		"CREATE OR REPLACE",
		"DROP IF EXISTS",
	}

	for _, pattern := range idempotentPatterns {
		if strings.Contains(upperSQL, pattern) {
			return true
		}
	}

	return false
}

// MakeIdempotent wraps SQL statements to make them idempotent
// This is a helper function for creating idempotent migrations
func MakeIdempotent(sql string, objectType string, objectName string) string {
	upperSQL := strings.ToUpper(strings.TrimSpace(sql))

	switch {
	case strings.HasPrefix(upperSQL, "CREATE TABLE"):
		return strings.Replace(sql, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS", 1)
	case strings.HasPrefix(upperSQL, "CREATE INDEX"):
		return strings.Replace(sql, "CREATE INDEX", "CREATE INDEX IF NOT EXISTS", 1)
	case strings.HasPrefix(upperSQL, "CREATE SCHEMA"):
		return strings.Replace(sql, "CREATE SCHEMA", "CREATE SCHEMA IF NOT EXISTS", 1)
	case strings.HasPrefix(upperSQL, "DROP TABLE"):
		return strings.Replace(sql, "DROP TABLE", "DROP TABLE IF EXISTS", 1)
	case strings.HasPrefix(upperSQL, "DROP INDEX"):
		return strings.Replace(sql, "DROP INDEX", "DROP INDEX IF EXISTS", 1)
	case strings.HasPrefix(upperSQL, "DROP SCHEMA"):
		return strings.Replace(sql, "DROP SCHEMA", "DROP SCHEMA IF EXISTS", 1)
	default:
		return sql
	}
}

// calculateChecksum calculates SHA256 checksum of content
func calculateChecksum(content string) string {
	hash := sha256.Sum256([]byte(content))
	return hex.EncodeToString(hash[:])
}

// ParseMigrationFilename parses a migration filename into version and name
func ParseMigrationFilename(filename string) (version, name string, isDown bool, err error) {
	// Remove .sql extension
	baseName := strings.TrimSuffix(filename, ".sql")
	if baseName == filename {
		return "", "", false, errors.New("invalid migration filename: must end with .sql")
	}

	// Check if it's a down migration
	if strings.HasSuffix(baseName, "_down") {
		isDown = true
		baseName = strings.TrimSuffix(baseName, "_down")
	}

	// Split into version and name
	parts := strings.SplitN(baseName, "_", 2)
	if len(parts) != 2 {
		return "", "", false, errors.New("invalid migration filename: must be {version}_{name}.sql")
	}

	return parts[0], parts[1], isDown, nil
}

// GenerateMigrationFilename generates a migration filename
func GenerateMigrationFilename(version, name string, isDown bool) string {
	if isDown {
		return fmt.Sprintf("%s_%s_down.sql", version, name)
	}
	return fmt.Sprintf("%s_%s.sql", version, name)
}
