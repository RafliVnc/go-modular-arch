package repository

import (
	"context"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"erp-internal/internal/modules/user/models"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.User{})
	require.NoError(t, err)
	return db
}

func TestUserRepository_CRUD(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	var createdUser *models.User

	t.Run("Create user", func(t *testing.T) {
		is := assert.New(t)
		user := &models.User{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "hashedpassword",
		}
		err := repo.Create(ctx, user)
		is.NoError(err)
		is.NotEmpty(user.ID)
		createdUser = user
	})

	t.Run("FindByEmail found", func(t *testing.T) {
		is := assert.New(t)
		found, err := repo.FindByEmail(ctx, "john@example.com")
		is.NoError(err)
		is.NotNil(found)
		is.Equal(createdUser.ID, found.ID)
	})

	t.Run("FindByEmail not found", func(t *testing.T) {
		is := assert.New(t)
		found, err := repo.FindByEmail(ctx, "nonexistent@example.com")
		is.ErrorIs(err, gorm.ErrRecordNotFound)
		is.Nil(found)
	})

	t.Run("FindByID found", func(t *testing.T) {
		is := assert.New(t)
		found, err := repo.FindByID(ctx, createdUser.ID)
		is.NoError(err)
		is.NotNil(found)
		is.Equal("John Doe", found.Name)
	})

	t.Run("FindByID not found", func(t *testing.T) {
		is := assert.New(t)
		found, err := repo.FindByID(ctx, "invalid-uuid")
		is.ErrorIs(err, gorm.ErrRecordNotFound)
		is.Nil(found)
	})

	t.Run("Update user", func(t *testing.T) {
		is := assert.New(t)
		createdUser.Name = "John Updated"
		err := repo.Update(ctx, createdUser)
		is.NoError(err)

		found, err := repo.FindByID(ctx, createdUser.ID)
		is.NoError(err)
		is.Equal("John Updated", found.Name)
	})

	t.Run("Delete user (soft delete)", func(t *testing.T) {
		is := assert.New(t)
		err := repo.Delete(ctx, createdUser.ID)
		is.NoError(err)

		// Regular query should not find soft deleted user
		found, err := repo.FindByID(ctx, createdUser.ID)
		is.ErrorIs(err, gorm.ErrRecordNotFound)
		is.Nil(found)

		// Unscoped query can find it
		var deletedUser models.User
		err = db.Unscoped().Where("id = ?", createdUser.ID).First(&deletedUser).Error
		is.NoError(err)
		is.True(deletedUser.DeletedAt.Valid)
	})
}

func TestUserRepository_FindAll(t *testing.T) {
	db := setupTestDB(t)
	repo := NewUserRepository(db)
	ctx := context.Background()

	// Seed test data
	users := []*models.User{
		{Name: "Alice Smith", Email: "alice@smith.com", Password: "pass"},
		{Name: "Bob Johnson", Email: "bob@johnson.com", Password: "pass"},
		{Name: "Charlie Brown", Email: "charlie@brown.com", Password: "pass"},
	}
	for _, u := range users {
		require.NoError(t, repo.Create(ctx, u))
	}

	t.Run("FindAll with nil request", func(t *testing.T) {
		is := assert.New(t)
		results, total, err := repo.FindAll(ctx, nil)
		is.NoError(err)
		is.Equal(int64(3), total)
		is.Len(results, 3)
	})

	t.Run("FindAll with Search filter", func(t *testing.T) {
		is := assert.New(t)
		req := &models.FindAllUsersRequest{
			Search: "Alice",
		}
		results, total, err := repo.FindAll(ctx, req)
		is.NoError(err)
		is.Equal(int64(1), total)
		is.Len(results, 1)
		is.Equal("Alice Smith", results[0].Name)
	})

	t.Run("FindAll with Name filter", func(t *testing.T) {
		is := assert.New(t)
		req := &models.FindAllUsersRequest{
			Name: "Bob",
		}
		results, total, err := repo.FindAll(ctx, req)
		is.NoError(err)
		is.Equal(int64(1), total)
		is.Len(results, 1)
		is.Equal("Bob Johnson", results[0].Name)
	})

	t.Run("FindAll with Email filter", func(t *testing.T) {
		is := assert.New(t)
		req := &models.FindAllUsersRequest{
			Email: "brown.com",
		}
		results, total, err := repo.FindAll(ctx, req)
		is.NoError(err)
		is.Equal(int64(1), total)
		is.Len(results, 1)
		is.Equal("Charlie Brown", results[0].Name)
	})

	t.Run("FindAll with pagination", func(t *testing.T) {
		is := assert.New(t)
		req := &models.FindAllUsersRequest{
			Page:  1,
			Limit: 2,
		}
		results, total, err := repo.FindAll(ctx, req)
		is.NoError(err)
		is.Equal(int64(3), total)
		is.Len(results, 2)
	})
}
