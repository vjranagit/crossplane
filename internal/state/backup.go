package state

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

// Backup creates a timestamped backup of the state database
func (s *Store) Backup(ctx context.Context, backupDir string) (string, error) {
	if err := os.MkdirAll(backupDir, 0755); err != nil {
		return "", fmt.Errorf("create backup directory: %w", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	backupPath := filepath.Join(backupDir, fmt.Sprintf("state-backup-%s.db", timestamp))

	// Get the database file path
	var dbPath string
	row := s.db.QueryRowContext(ctx, "PRAGMA database_list")
	var seq int
	var name string
	var file string
	if err := row.Scan(&seq, &name, &file); err != nil {
		return "", fmt.Errorf("get database path: %w", err)
	}
	dbPath = file

	// Copy the database file
	src, err := os.Open(dbPath)
	if err != nil {
		return "", fmt.Errorf("open source database: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(backupPath)
	if err != nil {
		return "", fmt.Errorf("create backup file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return "", fmt.Errorf("copy database: %w", err)
	}

	return backupPath, nil
}

// Restore replaces the current state with a backup
func (s *Store) Restore(ctx context.Context, backupPath string) error {
	// Verify backup file exists
	if _, err := os.Stat(backupPath); err != nil {
		return fmt.Errorf("backup file not found: %w", err)
	}

	// Get current database path
	var dbPath string
	row := s.db.QueryRowContext(ctx, "PRAGMA database_list")
	var seq int
	var name string
	var file string
	if err := row.Scan(&seq, &name, &file); err != nil {
		return fmt.Errorf("get database path: %w", err)
	}
	dbPath = file

	// Close the current database connection
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close database: %w", err)
	}

	// Backup current state before restoring
	tmpBackup := dbPath + ".pre-restore"
	if err := os.Rename(dbPath, tmpBackup); err != nil {
		return fmt.Errorf("backup current state: %w", err)
	}

	// Copy backup to current location
	src, err := os.Open(backupPath)
	if err != nil {
		os.Rename(tmpBackup, dbPath) // Restore original
		return fmt.Errorf("open backup file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(dbPath)
	if err != nil {
		os.Rename(tmpBackup, dbPath) // Restore original
		return fmt.Errorf("create database file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Rename(tmpBackup, dbPath) // Restore original
		return fmt.Errorf("copy backup: %w", err)
	}

	// Reopen database
	db, err := openDB(dbPath)
	if err != nil {
		os.Rename(tmpBackup, dbPath) // Restore original
		return fmt.Errorf("reopen database: %w", err)
	}
	s.db = db

	// Clean up temporary backup
	os.Remove(tmpBackup)

	return nil
}

// ListBackups returns available backups in the backup directory
func ListBackups(backupDir string) ([]string, error) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("read backup directory: %w", err)
	}

	var backups []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".db" {
			backups = append(backups, filepath.Join(backupDir, entry.Name()))
		}
	}

	return backups, nil
}
