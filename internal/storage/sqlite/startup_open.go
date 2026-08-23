package sqlite

import (
	"context"
	"database/sql"
	_ "modernc.org/sqlite"
	"time"
)

func StartupOpen(ctx context.Context, path string) (*Store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(8)
	s := &Store{DB: db, now: time.Now}
	migrateCtx := context.WithoutCancel(ctx)
	if err := s.Migrate(migrateCtx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}
