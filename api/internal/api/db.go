package api

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// RequiredSchemaVersion is the `PRAGMA user_version` the Next.js app's MIGRATIONS list reaches.
// The schema is owned by the Next.js app (src/lib/db.ts), so GORM's AutoMigrate is never used:
// models below only map onto the existing tables.
const RequiredSchemaVersion = 5

// OpenDB opens the shared SQLite file with the same settings as the Next.js app (WAL, foreign keys, busy timeout).
func OpenDB(path string) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_txlock=immediate", path)
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger:         logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{LogLevel: logger.Warn, IgnoreRecordNotFoundError: true}),
		TranslateError: true,
	})
	if err != nil {
		return nil, err
	}
	var version int
	if err := db.Raw("PRAGMA user_version").Scan(&version).Error; err != nil {
		return nil, err
	}
	if version < RequiredSchemaVersion {
		return nil, fmt.Errorf("database schema is version %d, need %d: start the Next.js app once so it applies its migrations", version, RequiredSchemaVersion)
	}
	return db, nil
}

func exists(db *gorm.DB, query string, args ...any) bool {
	var n int64
	db.Raw("SELECT COUNT(*) FROM ("+query+" LIMIT 1)", args...).Scan(&n)
	return n > 0
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
