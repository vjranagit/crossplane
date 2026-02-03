package state

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vjranagit/crossplane/internal/provider"
)

func TestBackupRestore(t *testing.T) {
	ctx := context.Background()

	// Create temporary directory for test
	tmpDir, err := os.MkdirTemp("", "state-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	stateFile := filepath.Join(tmpDir, "test.db")
	backupDir := filepath.Join(tmpDir, "backups")

	// Create initial state
	store, err := NewStore(stateFile)
	if err != nil {
		t.Fatal(err)
	}

	// Add a test resource
	testResource := &provider.Resource{
		ID:        "test-123",
		Type:      "test_resource",
		Provider:  "test",
		Name:      "example",
		Config:    []byte(`{"foo":"bar"}`),
		State:     []byte(`{"id":"test-123"}`),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := store.Save(ctx, testResource); err != nil {
		t.Fatal(err)
	}

	// Create backup
	backupPath, err := store.Backup(ctx, backupDir)
	if err != nil {
		t.Fatalf("Backup failed: %v", err)
	}

	if backupPath == "" {
		t.Fatal("Backup path is empty")
	}

	// Verify backup file exists
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("Backup file not created: %v", err)
	}

	// Modify the state
	testResource.Name = "modified"
	if err := store.Save(ctx, testResource); err != nil {
		t.Fatal(err)
	}

	// Verify modification
	retrieved, err := store.Get(ctx, "test-123")
	if err != nil {
		t.Fatal(err)
	}
	if retrieved.Name != "modified" {
		t.Error("Resource was not modified")
	}

	// Restore from backup
	if err := store.Restore(ctx, backupPath); err != nil {
		t.Fatalf("Restore failed: %v", err)
	}

	// Verify restoration
	restored, err := store.Get(ctx, "test-123")
	if err != nil {
		t.Fatal(err)
	}
	if restored.Name != "example" {
		t.Errorf("Expected name 'example', got '%s'", restored.Name)
	}

	store.Close()
}

func TestListBackups(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "backup-list-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create some test backup files
	backupFiles := []string{
		"state-backup-20240101-120000.db",
		"state-backup-20240102-120000.db",
	}

	for _, filename := range backupFiles {
		path := filepath.Join(tmpDir, filename)
		if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// List backups
	backups, err := ListBackups(tmpDir)
	if err != nil {
		t.Fatal(err)
	}

	if len(backups) != 2 {
		t.Errorf("Expected 2 backups, got %d", len(backups))
	}
}
