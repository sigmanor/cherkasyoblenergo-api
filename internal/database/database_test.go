package database

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"cherkasyoblenergo-api/internal/config"
	"cherkasyoblenergo-api/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestConnectDB_SQLite(t *testing.T) {
	tempFile, err := os.CreateTemp("", "test_*.db")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	tempFile.Close()
	defer os.Remove(tempFile.Name())

	cfg := config.Config{
		DBName:   tempFile.Name(),
		LogLevel: "silent",
	}

	db, err := ConnectDB(cfg)
	if err != nil {
		t.Fatalf("ConnectDB failed: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get underlying sql.DB: %v", err)
	}

	if err := sqlDB.Ping(); err != nil {
		t.Errorf("failed to ping database: %v", err)
	}

	sqlDB.Close()
}

func TestConnectDB_ConcurrentReadThenWriteTransactions(t *testing.T) {
	db, err := ConnectDB(config.Config{
		DBName:   filepath.Join(t.TempDir(), "test.db"),
		LogLevel: "silent",
	})
	require.NoError(t, err)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	defer sqlDB.Close()

	require.NoError(t, db.AutoMigrate(&models.IPRateLimit{}))
	require.NoError(t, db.Create(&models.IPRateLimit{IP: "192.0.2.1", WindowStart: time.Now()}).Error)

	const requests = 100
	errs := make(chan error, requests)
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- db.Transaction(func(tx *gorm.DB) error {
				var entry models.IPRateLimit
				if err := tx.Where("ip = ?", "192.0.2.1").First(&entry).Error; err != nil {
					return err
				}
				entry.RequestCount++
				return tx.Save(&entry).Error
			})
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		assert.NoError(t, err)
	}

	var entry models.IPRateLimit
	require.NoError(t, db.Where("ip = ?", "192.0.2.1").First(&entry).Error)
	assert.Equal(t, requests, entry.RequestCount)
}
