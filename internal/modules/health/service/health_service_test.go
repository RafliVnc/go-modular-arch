package service

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestHealthService_Check(t *testing.T) {
	t.Run("returns healthy when DB is connected", func(t *testing.T) {
		is := assert.New(t)
		db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		require.NoError(t, err)

		svc := NewHealthService(db)
		res, isHealthy := svc.Check(context.Background())

		is.True(isHealthy)
		is.Equal("healthy", res.Status)
		is.Equal("connected", res.Services["database"])
		is.NotEmpty(res.Timestamp)
	})

	t.Run("returns unhealthy when DB connection is closed", func(t *testing.T) {
		is := assert.New(t)
		db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		require.NoError(t, err)

		sqlDB, err := db.DB()
		require.NoError(t, err)
		err = sqlDB.Close()
		require.NoError(t, err)

		svc := NewHealthService(db)
		res, isHealthy := svc.Check(context.Background())

		is.False(isHealthy)
		is.Equal("unhealthy", res.Status)
		is.Equal("disconnected", res.Services["database"])
	})
}
