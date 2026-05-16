package migrations

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Migration represents a single migration file
type Migration struct {
	Version     string
	Name        string
	UpSQL       string
	DownSQL     string
}

// Runner handles database migrations
type Runner struct {
	db       *sql.DB
	migrationsPath string
}

// NewRunner creates a new migration runner
func NewRunner(db *sql.DB, migrationsPath string) *Runner {
	return &Runner{
		db:       db,
		migrationsPath: migrationsPath,
	}
}

// Run executes pending migrations
func (r *Runner) Run() error {
	migrations, err := r.readMigrations()
	if err != nil {
		return fmt.Errorf("failed to read migrations: %w", err)
	}

	if len(migrations) == 0 {
		fmt.Println("No migrations found")
		return nil
	}

	// Sort migrations by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})

	for _, m := range migrations {
		fmt.Printf("Applying migration: %s - %s\n", m.Version, m.Name)
		if err := r.runMigration(m); err != nil {
			return fmt.Errorf("failed to apply migration %s: %w", m.Version, err)
		}
	}

	fmt.Printf("Successfully applied %d migrations\n", len(migrations))
	return nil
}

// readMigrations reads all migration files from the migrations directory
func (r *Runner) readMigrations() ([]Migration, error) {
	files, err := os.ReadDir(r.migrationsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var migrations []Migration
	seenVersions := make(map[string]bool)

	for _, f := range files {
		if f.IsDir() || !strings.HasSuffix(f.Name(), ".sql") {
			continue
		}

		name := f.Name()
		parts := strings.Split(name, "_")
		if len(parts) < 2 {
			continue
		}

		version := parts[0]
		if seenVersions[version] {
			continue
		}
		seenVersions[version] = true

		upFile := filepath.Join(r.migrationsPath, version+"_init_schema.up.sql")
		downFile := filepath.Join(r.migrationsPath, version+"_init_schema.down.sql")

		upSQL, err := os.ReadFile(upFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read up migration %s: %w", version, err)
		}

		downSQL, err := os.ReadFile(downFile)
		if err != nil {
			return nil, fmt.Errorf("failed to read down migration %s: %w", version, err)
		}

		// Extract name from filename
		nameParts := strings.Split(strings.TrimSuffix(name, ".sql"), "_")
		nameStr := strings.Join(nameParts[2:], " ")

		migrations = append(migrations, Migration{
			Version: version,
			Name:    nameStr,
			UpSQL:   string(upSQL),
			DownSQL: string(downSQL),
		})
	}

	return migrations, nil
}

// runMigration executes a single migration
func (r *Runner) runMigration(m Migration) error {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Execute up migration
	if _, err := tx.Exec(m.UpSQL); err != nil {
		return fmt.Errorf("failed to execute up migration: %w", err)
	}

	// Record migration in migrations table
	_, err = tx.Exec("CREATE TABLE IF NOT EXISTS schema_migrations (version VARCHAR(255) PRIMARY KEY, name TEXT, applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP)")
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	_, err = tx.Exec("INSERT INTO schema_migrations (version, name) VALUES (?, ?)", m.Version, m.Name)
	if err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Printf("  Applied: %s\n", m.Name)
	return nil
}

// Rollback rolls back the last migration
func (r *Runner) Rollback() error {
	// Get current version
	var version string
	err := r.db.QueryRow("SELECT version FROM schema_migrations ORDER BY applied_at DESC LIMIT 1").Scan(&version)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("no migrations to rollback")
		}
		return fmt.Errorf("failed to get current version: %w", err)
	}

	// Read down migration
	downFile := filepath.Join(r.migrationsPath, version+"_init_schema.down.sql")
	downSQL, err := os.ReadFile(downFile)
	if err != nil {
		return fmt.Errorf("failed to read down migration: %w", err)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// Execute down migration
	if _, err := tx.Exec(string(downSQL)); err != nil {
		return fmt.Errorf("failed to execute down migration: %w", err)
	}

	// Remove migration record
	_, err = tx.Exec("DELETE FROM schema_migrations WHERE version = ?", version)
	if err != nil {
		return fmt.Errorf("failed to remove migration record: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Printf("Rolled back migration: %s\n", version)
	return nil
}

// Status returns the status of all migrations
func (r *Runner) Status() error {
	migrations, err := r.readMigrations()
	if err != nil {
		return fmt.Errorf("failed to read migrations: %w", err)
	}

	fmt.Println("Migration Status:")
	fmt.Println("================")

	for _, m := range migrations {
		var exists bool
		err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = ?)", m.Version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check migration status: %w", err)
		}

		status := "PENDING"
		if exists {
			status = "APPLIED"
		}
		fmt.Printf("[%s] %s - %s\n", status, m.Version, m.Name)
	}

	return nil
}