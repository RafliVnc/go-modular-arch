package database

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type TestItem struct {
	ID   uint `gorm:"primaryKey"`
	Name string
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&TestItem{})
	require.NoError(t, err)
	return db
}

func TestWithTx_CommitAndRollback(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("successful transaction commits changes", func(t *testing.T) {
		is := assert.New(t)
		err := WithTx(ctx, db, func(txCtx context.Context) error {
			txDB := GetDB(txCtx, db)
			is.NotEqual(db, txDB) // verifies txDB is the transaction instance
			return txDB.Create(&TestItem{Name: "Item 1"}).Error
		})
		is.NoError(err)

		var count int64
		db.Model(&TestItem{}).Count(&count)
		is.Equal(int64(1), count)
	})

	t.Run("failing transaction rollbacks changes", func(t *testing.T) {
		is := assert.New(t)
		expectedErr := errors.New("something went wrong")

		err := WithTx(ctx, db, func(txCtx context.Context) error {
			txDB := GetDB(txCtx, db)
			if err := txDB.Create(&TestItem{Name: "Item 2"}).Error; err != nil {
				return err
			}
			return expectedErr
		})
		is.ErrorIs(err, expectedErr)

		var item TestItem
		err = db.Where("name = ?", "Item 2").First(&item).Error
		is.ErrorIs(err, gorm.ErrRecordNotFound)
	})
}

func TestGetDB_Fallback(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	t.Run("GetDB returns defaultDB when not in transaction", func(t *testing.T) {
		is := assert.New(t)
		resDB := GetDB(ctx, db)
		is.NotNil(resDB)

		// Can perform standard queries
		var count int64
		err := resDB.Model(&TestItem{}).Count(&count).Error
		is.NoError(err)
	})
}
