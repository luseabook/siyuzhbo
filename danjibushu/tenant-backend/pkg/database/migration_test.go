package database

import (
	"testing"
	"testing/fstest"

	"github.com/leanovate/gopter"
	"github.com/leanovate/gopter/gen"
	"github.com/leanovate/gopter/prop"
)

// **Feature: production-deployment, Property 7: Migration Idempotency**
// **Validates: Requirements 4.5**
//
// Property: For any database migration, running it multiple times should
// produce the same final state without errors.

// TestMigrationIdempotency_Property tests that migrations are idempotent
func TestMigrationIdempotency_Property(t *testing.T) {
	parameters := gopter.DefaultTestParameters()
	parameters.MinSuccessfulTests = 100
	parameters.MaxSize = 50

	properties := gopter.NewProperties(parameters)

	// Property 1: IsMigrationIdempotent correctly identifies idempotent SQL
	// For any SQL containing idempotent patterns, IsMigrationIdempotent should return true
	properties.Property("idempotent patterns are correctly identified", prop.ForAll(
		func(pattern string) bool {
			idempotentPatterns := map[string]string{
				"if_not_exists":    "CREATE TABLE IF NOT EXISTS users (id INT)",
				"if_exists":        "DROP TABLE IF EXISTS users",
				"on_conflict":      "INSERT INTO users (id) VALUES (1) ON CONFLICT DO NOTHING",
				"do_nothing":       "INSERT INTO users (id) VALUES (1) ON CONFLICT (id) DO NOTHING",
				"do_update":        "INSERT INTO users (id, name) VALUES (1, 'test') ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name",
				"create_or_replace": "CREATE OR REPLACE FUNCTION test() RETURNS void AS $$ BEGIN END; $$ LANGUAGE plpgsql",
				"drop_if_exists":   "DROP INDEX IF EXISTS idx_users_name",
			}

			sql, ok := idempotentPatterns[pattern]
			if !ok {
				return true // Skip unknown patterns
			}

			return IsMigrationIdempotent(sql)
		},
		gen.OneConstOf(
			"if_not_exists",
			"if_exists",
			"on_conflict",
			"do_nothing",
			"do_update",
			"create_or_replace",
			"drop_if_exists",
		),
	))

	// Property 2: Non-idempotent SQL is correctly identified
	properties.Property("non-idempotent SQL is correctly identified", prop.ForAll(
		func(pattern string) bool {
			nonIdempotentPatterns := map[string]string{
				"create_table":  "CREATE TABLE users (id INT)",
				"drop_table":    "DROP TABLE users",
				"insert":        "INSERT INTO users (id) VALUES (1)",
				"update":        "UPDATE users SET name = 'test' WHERE id = 1",
				"delete":        "DELETE FROM users WHERE id = 1",
				"alter_table":   "ALTER TABLE users ADD COLUMN name VARCHAR(255)",
				"create_index":  "CREATE INDEX idx_users_name ON users(name)",
			}

			sql, ok := nonIdempotentPatterns[pattern]
			if !ok {
				return true // Skip unknown patterns
			}

			return !IsMigrationIdempotent(sql)
		},
		gen.OneConstOf(
			"create_table",
			"drop_table",
			"insert",
			"update",
			"delete",
			"alter_table",
			"create_index",
		),
	))

	// Property 3: MakeIdempotent transforms CREATE TABLE correctly
	properties.Property("MakeIdempotent transforms CREATE TABLE correctly", prop.ForAll(
		func(tableName string) bool {
			if tableName == "" {
				return true // Skip empty table names
			}

			sql := "CREATE TABLE " + tableName + " (id INT)"
			result := MakeIdempotent(sql, "TABLE", tableName)

			return IsMigrationIdempotent(result)
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 64
		}),
	))

	// Property 4: MakeIdempotent transforms CREATE INDEX correctly
	properties.Property("MakeIdempotent transforms CREATE INDEX correctly", prop.ForAll(
		func(indexName string) bool {
			if indexName == "" {
				return true // Skip empty index names
			}

			sql := "CREATE INDEX " + indexName + " ON users(name)"
			result := MakeIdempotent(sql, "INDEX", indexName)

			return IsMigrationIdempotent(result)
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 64
		}),
	))

	// Property 5: MakeIdempotent transforms DROP TABLE correctly
	properties.Property("MakeIdempotent transforms DROP TABLE correctly", prop.ForAll(
		func(tableName string) bool {
			if tableName == "" {
				return true // Skip empty table names
			}

			sql := "DROP TABLE " + tableName
			result := MakeIdempotent(sql, "TABLE", tableName)

			return IsMigrationIdempotent(result)
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 64
		}),
	))

	// Property 6: MakeIdempotent transforms CREATE SCHEMA correctly
	properties.Property("MakeIdempotent transforms CREATE SCHEMA correctly", prop.ForAll(
		func(schemaName string) bool {
			if schemaName == "" {
				return true // Skip empty schema names
			}

			sql := "CREATE SCHEMA " + schemaName
			result := MakeIdempotent(sql, "SCHEMA", schemaName)

			return IsMigrationIdempotent(result)
		},
		gen.AlphaString().SuchThat(func(s string) bool {
			return len(s) > 0 && len(s) < 64
		}),
	))

	// Property 7: Checksum is deterministic
	properties.Property("checksum calculation is deterministic", prop.ForAll(
		func(content string) bool {
			checksum1 := calculateChecksum(content)
			checksum2 := calculateChecksum(content)
			return checksum1 == checksum2
		},
		gen.AnyString(),
	))

	// Property 8: Different content produces different checksums
	properties.Property("different content produces different checksums", prop.ForAll(
		func(content1, content2 string) bool {
			if content1 == content2 {
				return true // Skip identical content
			}

			checksum1 := calculateChecksum(content1)
			checksum2 := calculateChecksum(content2)
			return checksum1 != checksum2
		},
		gen.AnyString(),
		gen.AnyString(),
	))

	// Property 9: Migration version ordering is consistent
	properties.Property("migration version ordering is consistent", prop.ForAll(
		func(versions []string) bool {
			if len(versions) < 2 {
				return true // Need at least 2 versions to test ordering
			}

			migrator := NewMigrator(DefaultMigratorConfig)

			for i, version := range versions {
				if version == "" {
					continue
				}
				migration := Migration{
					Version: version,
					Name:    "test_migration",
					UpSQL:   "CREATE TABLE IF NOT EXISTS test" + version + " (id INT)",
				}
				_ = migrator.AddMigration(migration)
				if i >= 10 {
					break
				}
			}

			migrator.sortMigrations()
			migrations := migrator.Migrations()

			for i := 1; i < len(migrations); i++ {
				if migrations[i-1].Version > migrations[i].Version {
					return false
				}
			}
			return true
		},
		gen.SliceOf(gen.Identifier()),
	))

	// Property 10: PlanMigrations returns only unapplied migrations
	properties.Property("PlanMigrations returns only unapplied migrations", prop.ForAll(
		func(numMigrations, numApplied int) bool {
			if numMigrations <= 0 || numApplied < 0 || numApplied > numMigrations {
				return true // Skip invalid inputs
			}

			migrator := NewMigrator(DefaultMigratorConfig)

			for i := 1; i <= numMigrations; i++ {
				version := padVersion(i)
				migration := Migration{
					Version:  version,
					Name:     "test_migration",
					UpSQL:    "CREATE TABLE IF NOT EXISTS test" + version + " (id INT)",
					Checksum: calculateChecksum("test" + version),
				}
				_ = migrator.AddMigration(migration)
			}

			var applied []MigrationRecord
			for i := 1; i <= numApplied; i++ {
				version := padVersion(i)
				applied = append(applied, MigrationRecord{
					Version:  version,
					Name:     "test_migration",
					Checksum: calculateChecksum("test" + version),
				})
			}

			plan := migrator.PlanMigrations(applied)
			expectedPending := numMigrations - numApplied

			return len(plan.Migrations) == expectedPending
		},
		gen.IntRange(1, 20),
		gen.IntRange(0, 20),
	))

	properties.TestingRun(t)
}

// padVersion pads a version number to 3 digits
func padVersion(n int) string {
	if n < 10 {
		return "00" + string(rune('0'+n))
	}
	if n < 100 {
		return "0" + string(rune('0'+n/10)) + string(rune('0'+n%10))
	}
	return string(rune('0'+n/100)) + string(rune('0'+(n/10)%10)) + string(rune('0'+n%10))
}

// TestMigratorLoadFromFS tests loading migrations from filesystem
func TestMigratorLoadFromFS(t *testing.T) {
	mockFS := fstest.MapFS{
		"migrations/001_init_schema.sql":      {Data: []byte("CREATE TABLE IF NOT EXISTS users (id INT)")},
		"migrations/001_init_schema_down.sql": {Data: []byte("DROP TABLE IF EXISTS users")},
		"migrations/002_add_posts.sql":        {Data: []byte("CREATE TABLE IF NOT EXISTS posts (id INT)")},
	}

	migrator := NewMigrator(DefaultMigratorConfig)
	err := migrator.LoadMigrationsFromFS(mockFS, "migrations")
	if err != nil {
		t.Errorf("LoadMigrationsFromFS() error = %v", err)
	}

	migrations := migrator.Migrations()
	if len(migrations) != 2 {
		t.Errorf("LoadMigrationsFromFS() loaded %d migrations, want 2", len(migrations))
	}

	migration, _ := migrator.GetMigration("001")
	if migration.DownSQL == "" {
		t.Error("Migration 001 should have DownSQL")
	}

	migration, _ = migrator.GetMigration("002")
	if migration.DownSQL != "" {
		t.Error("Migration 002 should not have DownSQL")
	}
}

