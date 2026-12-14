package postgre

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	mu          sync.Mutex
	connections = map[string]*gorm.DB{}
)

// DSN builds a PostgreSQL connection URL from DATABASE_URL (when prefix is
// empty) or DB_<FIELD> / DB_<PREFIX>_<FIELD> environment variables.
func DSN(prefix string) (string, error) {
	if prefix == "" {
		if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
			return dsn, nil
		}
	}

	host := os.Getenv(envKey(prefix, "HOST"))
	port := os.Getenv(envKey(prefix, "PORT"))
	name := os.Getenv(envKey(prefix, "NAME"))
	user := os.Getenv(envKey(prefix, "USER"))
	pass := os.Getenv(envKey(prefix, "PASS"))
	ssl := SSLMode(envKey(prefix, "SSL"))

	if host == "" || name == "" || user == "" {
		return "", fmt.Errorf("konfigurasi database %s/%s/%s wajib diisi",
			envKey(prefix, "HOST"), envKey(prefix, "NAME"), envKey(prefix, "USER"))
	}
	if port == "" {
		port = "5432"
	}

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     fmt.Sprintf("%s:%s", host, port),
		Path:     "/" + name,
		RawQuery: "sslmode=" + url.QueryEscape(ssl),
	}
	return u.String(), nil
}

// Init opens (or returns the cached handle to) a GORM Postgres connection for
// the given env var prefix, configures connection pooling, and pings the DB.
func Init(prefix string) (*gorm.DB, error) {
	mu.Lock()
	defer mu.Unlock()

	if db, ok := connections[prefix]; ok {
		return db, nil
	}

	dsn, err := DSN(prefix)
	if err != nil {
		return nil, err
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gagal mengakses sql.DB dari GORM: %w", err)
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, fmt.Errorf("database tidak merespons: %w (gagal menutup koneksi: %v)", err, closeErr)
		}
		return nil, fmt.Errorf("database tidak merespons: %w", err)
	}

	connections[prefix] = db
	return db, nil
}

// Get returns a previously initialized connection, or nil if Init wasn't called
// for the given prefix.
func Get(prefix string) *gorm.DB {
	mu.Lock()
	defer mu.Unlock()
	return connections[prefix]
}

// envKey builds the connection env var name for a field. An empty prefix yields
// the unprefixed form (DB_HOST); a non-empty prefix yields DB_<PREFIX>_<FIELD>.
func envKey(prefix, field string) string {
	if prefix == "" {
		return "DB_" + field
	}
	return "DB_" + prefix + "_" + field
}
