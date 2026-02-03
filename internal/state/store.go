package state

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"github.com/vjranagit/crossplane/internal/provider"
)

type Store struct {
	db *sql.DB
}

func NewStore(path string) (*Store, error) {
	db, err := openDB(path)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Save(ctx context.Context, resource *provider.Resource) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO resources
		(id, type, provider, name, config, state, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, resource.ID, resource.Type, resource.Provider, resource.Name,
		resource.Config, resource.State, resource.CreatedAt, resource.UpdatedAt)
	return err
}

func (s *Store) Get(ctx context.Context, id string) (*provider.Resource, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, type, provider, name, config, state, created_at, updated_at
		FROM resources WHERE id = ?
	`, id)

	var r provider.Resource
	err := row.Scan(&r.ID, &r.Type, &r.Provider, &r.Name,
		&r.Config, &r.State, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if len(r.State) > 0 {
		json.Unmarshal(r.State, &r.Attributes)
	}

	return &r, nil
}

func (s *Store) List(ctx context.Context) ([]*provider.Resource, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, type, provider, name, config, state, created_at, updated_at
		FROM resources ORDER BY created_at
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var resources []*provider.Resource
	for rows.Next() {
		var r provider.Resource
		err := rows.Scan(&r.ID, &r.Type, &r.Provider, &r.Name,
			&r.Config, &r.State, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return nil, err
		}

		if len(r.State) > 0 {
			json.Unmarshal(r.State, &r.Attributes)
		}

		resources = append(resources, &r)
	}

	return resources, rows.Err()
}

func (s *Store) Delete(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM resources WHERE id = ?", id)
	return err
}

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	if err := initSchema(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initSchema(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS resources (
			id TEXT PRIMARY KEY,
			type TEXT NOT NULL,
			provider TEXT NOT NULL,
			name TEXT NOT NULL,
			config TEXT NOT NULL,
			state TEXT NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		);

		CREATE INDEX IF NOT EXISTS idx_provider ON resources(provider);
		CREATE INDEX IF NOT EXISTS idx_type ON resources(type);
	`)
	return err
}
