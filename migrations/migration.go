package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aerodoge/go-EventContract/pkg/database"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

type MigrationManager struct {
	db     *database.Database
	config *MigrationConfig
}

type MigrationConfig struct {
	MigrationDir string
	DatabaseURL  string
}

func NewMigrationManager(db *database.Database, config *MigrationConfig) *MigrationManager {
	return &MigrationManager{
		db:     db,
		config: config,
	}
}

// RunMigrations 执行数据库迁移
func (m *MigrationManager) RunMigrations(ctx context.Context) error {
	// 获取数据库连接
	db, err := sql.Open("postgres", m.config.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	// 创建数据库驱动
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create database driver: %v", err)
	}

	// 创建迁移实例
	migrator, err := migrate.NewWithDatabaseInstance(
		"file://"+m.config.MigrationDir,
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %v", err)
	}

	// 执行迁移
	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration failed: %v", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// RunDownMigrations 回滚迁移
func (m *MigrationManager) RunDownMigrations(ctx context.Context) error {
	db, err := sql.Open("postgres", m.config.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create database driver: %v", err)
	}

	migrator, err := migrate.NewWithDatabaseInstance(
		"file://"+m.config.MigrationDir,
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrator: %v", err)
	}

	if err := migrator.Down(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("down migration failed: %v", err)
	}

	log.Println("Database migrations rolled back successfully")
	return nil
}

// CreateMigration 创建新的迁移文件
func (m *MigrationManager) CreateMigration(name string) error {
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s.up.sql", timestamp, name)
	filepath := fmt.Sprintf("%s/%s", m.config.MigrationDir, filename)

	// 创建迁移文件内容
	content := fmt.Sprintf(`-- Migration: %s
-- Created: %s

BEGIN;

-- Add your migration SQL here

COMMIT;`, name, time.Now().Format(time.RFC3339))

	// 写入文件
	err := os.WriteFile(filepath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("failed to create migration file: %v", err)
	}

	log.Printf("Created migration file: %s", filepath)
	return nil
}

// GetMigrationStatus 获取迁移状态
func (m *MigrationManager) GetMigrationStatus(ctx context.Context) ([]string, error) {
	db, err := sql.Open("postgres", m.config.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %v", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to create database driver: %v", err)
	}

	migrator, err := migrate.NewWithDatabaseInstance(
		"file://"+m.config.MigrationDir,
		"postgres",
		driver,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create migrator: %v", err)
	}

	version, dirty, err := migrator.Version()
	if err != nil {
		return nil, fmt.Errorf("failed to get migration version: %v", err)
	}

	status := fmt.Sprintf("Version: %d, Dirty: %v", version, dirty)
	return []string{status}, nil
}
