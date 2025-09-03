package database

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"
	"sort"
	"strings"
)

// Migration represents a database migration
type Migration struct {
	Version string
	Name    string
	SQL     string
}

// RunMigrations executes all pending migrations
func RunMigrations() error {
	// Create migrations table if it doesn't exist
	if err := createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Load migration files
	migrations, err := loadMigrations()
	if err != nil {
		return fmt.Errorf("failed to load migrations: %w", err)
	}

	// Get applied migrations
	appliedMigrations, err := getAppliedMigrations()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}

	// Execute pending migrations
	for _, migration := range migrations {
		if !contains(appliedMigrations, migration.Version) {
			log.Printf("Running migration: %s - %s", migration.Version, migration.Name)
			
			if err := executeMigration(migration); err != nil {
				return fmt.Errorf("failed to execute migration %s: %w", migration.Version, err)
			}
			
			if err := markMigrationAsApplied(migration); err != nil {
				return fmt.Errorf("failed to mark migration as applied %s: %w", migration.Version, err)
			}
			
			log.Printf("Successfully applied migration: %s", migration.Version)
		}
	}

	log.Println("All migrations completed successfully")
	return nil
}

func createMigrationsTable() error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`
	
	_, err := DB.Exec(context.Background(), query)
	return err
}

func loadMigrations() ([]Migration, error) {
	var migrations []Migration
	
	// Load the initial schema migration
	schemaSQL, err := ioutil.ReadFile("database/schema.sql")
	if err != nil {
		return nil, fmt.Errorf("failed to read schema.sql: %w", err)
	}
	
	migrations = append(migrations, Migration{
		Version: "001",
		Name:    "initial_schema",
		SQL:     string(schemaSQL),
	})

	// Load other migration files from database/migrations/ if they exist
	migrationFiles, err := filepath.Glob("database/migrations/*.sql")
	if err == nil {
		sort.Strings(migrationFiles)
		
		for _, file := range migrationFiles {
			content, err := ioutil.ReadFile(file)
			if err != nil {
				return nil, fmt.Errorf("failed to read migration file %s: %w", file, err)
			}
			
			filename := filepath.Base(file)
			parts := strings.SplitN(filename, "_", 2)
			if len(parts) < 2 {
				continue
			}
			
			version := parts[0]
			name := strings.TrimSuffix(parts[1], ".sql")
			
			migrations = append(migrations, Migration{
				Version: version,
				Name:    name,
				SQL:     string(content),
			})
		}
	}
	
	return migrations, nil
}

func getAppliedMigrations() ([]string, error) {
	var versions []string
	
	rows, err := DB.Query(context.Background(), "SELECT version FROM schema_migrations ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		versions = append(versions, version)
	}
	
	return versions, rows.Err()
}

func executeMigration(migration Migration) error {
	_, err := DB.Exec(context.Background(), migration.SQL)
	return err
}

func markMigrationAsApplied(migration Migration) error {
	query := "INSERT INTO schema_migrations (version, name) VALUES ($1, $2)"
	_, err := DB.Exec(context.Background(), query, migration.Version, migration.Name)
	return err
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}