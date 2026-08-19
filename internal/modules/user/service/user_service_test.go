package service

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"erp-internal/internal/modules/user/models"
	"erp-internal/internal/modules/user/repository"
	"erp-internal/internal/pkg/apperror"
)

type mockUserRepo struct {
	createFunc      func(ctx context.Context, user *models.User) error
	findByEmailFunc func(ctx context.Context, email string) (*models.User, error)
	findByIDFunc    func(ctx context.Context, id string) (*models.User, error)
	findAllFunc     func(ctx context.Context, req *models.FindAllUsersRequest) ([]models.User, int64, error)
	updateFunc      func(ctx context.Context, user *models.User) error
	deleteFunc      func(ctx context.Context, id string) error
}

func (m *mockUserRepo) Create(ctx context.Context, user *models.User) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	if m.findByEmailFunc != nil {
		return m.findByEmailFunc(ctx, email)
	}
	return nil, nil
}

func (m *mockUserRepo) FindByID(ctx context.Context, id string) (*models.User, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockUserRepo) FindAll(ctx context.Context, req *models.FindAllUsersRequest) ([]models.User, int64, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx, req)
	}
	return nil, 0, nil
}

func (m *mockUserRepo) Update(ctx context.Context, user *models.User) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, user)
	}
	return nil
}

func (m *mockUserRepo) Delete(ctx context.Context, id string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

func setupServiceTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	err = db.AutoMigrate(&models.User{})
	require.NoError(t, err)
	return db
}

func TestUserService_Create(t *testing.T) {
	db := setupServiceTestDB(t)
	validate := validator.New()
	ctx := context.Background()

	t.Run("fails validation on invalid request", func(t *testing.T) {
		is := assert.New(t)
		svc := NewUserService(db, &mockUserRepo{}, validate)
		res, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:  "J",
			Email: "invalid-email",
		})
		is.Error(err)
		is.Nil(res)
	})

	t.Run("fails on duplicate email conflict", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: "1", Email: email}, nil
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "securePassword123",
		})
		is.Error(err)
		var appErr *apperror.AppError
		is.True(errors.As(err, &appErr))
		is.Equal(409, appErr.Code)
		is.Nil(res)
	})

	t.Run("fails on repository FindByEmail error", func(t *testing.T) {
		is := assert.New(t)
		dbErr := errors.New("db error")
		mockRepo := &mockUserRepo{
			findByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, dbErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "securePassword123",
		})
		is.ErrorIs(err, dbErr)
		is.Nil(res)
	})

	t.Run("fails on repository Create error", func(t *testing.T) {
		is := assert.New(t)
		createErr := errors.New("cannot create user")
		mockRepo := &mockUserRepo{
			findByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, gorm.ErrRecordNotFound
			},
			createFunc: func(ctx context.Context, user *models.User) error {
				return createErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "securePassword123",
		})
		is.ErrorIs(err, createErr)
		is.Nil(res)
	})

	t.Run("successfully creates user", func(t *testing.T) {
		is := assert.New(t)
		repo := repository.NewUserRepository(db)
		svc := NewUserService(db, repo, validate)

		res, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "unique@example.com",
			Password: "securePassword123",
		})
		is.NoError(err)
		is.NotNil(res)
		is.Equal("John Doe", res.Name)
		is.Equal("unique@example.com", res.Email)
	})
}

func TestUserService_FindAll(t *testing.T) {
	db := setupServiceTestDB(t)
	validate := validator.New()
	ctx := context.Background()

	t.Run("returns internal error on repo failure", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findAllFunc: func(ctx context.Context, req *models.FindAllUsersRequest) ([]models.User, int64, error) {
				return nil, 0, errors.New("query failed")
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, total, err := svc.FindAll(ctx, nil)
		is.Error(err)
		is.Equal(int64(0), total)
		is.Nil(res)
	})

	t.Run("successfully returns list of users", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findAllFunc: func(ctx context.Context, req *models.FindAllUsersRequest) ([]models.User, int64, error) {
				return []models.User{{ID: "1", Name: "Alice"}}, 1, nil
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, total, err := svc.FindAll(ctx, nil)
		is.NoError(err)
		is.Equal(int64(1), total)
		is.Len(res, 1)
	})
}

func TestUserService_Update(t *testing.T) {
	db := setupServiceTestDB(t)
	validate := validator.New()
	ctx := context.Background()

	t.Run("fails validation on invalid request", func(t *testing.T) {
		is := assert.New(t)
		svc := NewUserService(db, &mockUserRepo{}, validate)
		res, err := svc.Update(ctx, "id", &models.UpdateUserRequest{Name: "A"})
		is.Error(err)
		is.Nil(res)
	})

	t.Run("fails when user not found (404)", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Update(ctx, "nonexistent-id", &models.UpdateUserRequest{
			Name:  "Jane Doe",
			Email: "jane@example.com",
		})
		is.Error(err)
		var appErr *apperror.AppError
		is.True(errors.As(err, &appErr))
		is.Equal(404, appErr.Code)
		is.Nil(res)
	})

	t.Run("fails on generic findByID error", func(t *testing.T) {
		is := assert.New(t)
		dbErr := errors.New("db find error")
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return nil, dbErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Update(ctx, "id", &models.UpdateUserRequest{
			Name:  "Jane Doe",
			Email: "jane@example.com",
		})
		is.ErrorIs(err, dbErr)
		is.Nil(res)
	})

	t.Run("fails when new email is taken by another user (409)", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return &models.User{ID: "user-1", Email: "old@example.com"}, nil
			},
			findByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return &models.User{ID: "user-2", Email: "new@example.com"}, nil
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Update(ctx, "user-1", &models.UpdateUserRequest{
			Name:  "Jane Doe",
			Email: "new@example.com",
		})
		is.Error(err)
		var appErr *apperror.AppError
		is.True(errors.As(err, &appErr))
		is.Equal(409, appErr.Code)
		is.Nil(res)
	})

	t.Run("fails on generic findByEmail error", func(t *testing.T) {
		is := assert.New(t)
		dbErr := errors.New("email lookup error")
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return &models.User{ID: "user-1", Email: "old@example.com"}, nil
			},
			findByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, dbErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Update(ctx, "user-1", &models.UpdateUserRequest{
			Name:  "Jane Doe",
			Email: "new@example.com",
		})
		is.ErrorIs(err, dbErr)
		is.Nil(res)
	})

	t.Run("fails on repository update error", func(t *testing.T) {
		is := assert.New(t)
		updateErr := errors.New("update query failed")
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return &models.User{ID: "user-1", Email: "same@example.com"}, nil
			},
			updateFunc: func(ctx context.Context, user *models.User) error {
				return updateErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		res, err := svc.Update(ctx, "user-1", &models.UpdateUserRequest{
			Name:  "Jane Doe",
			Email: "same@example.com",
		})
		is.ErrorIs(err, updateErr)
		is.Nil(res)
	})

	t.Run("successfully updates user", func(t *testing.T) {
		is := assert.New(t)
		repo := repository.NewUserRepository(db)
		svc := NewUserService(db, repo, validate)

		created, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "Old Name",
			Email:    "oldname@example.com",
			Password: "securePassword123",
		})
		require.NoError(t, err)

		updated, err := svc.Update(ctx, created.ID, &models.UpdateUserRequest{
			Name:  "New Name",
			Email: "newname@example.com",
		})
		is.NoError(err)
		is.NotNil(updated)
		is.Equal("New Name", updated.Name)
		is.Equal("newname@example.com", updated.Email)
	})
}

func TestUserService_Delete(t *testing.T) {
	db := setupServiceTestDB(t)
	validate := validator.New()
	ctx := context.Background()

	t.Run("fails when user not found (404)", func(t *testing.T) {
		is := assert.New(t)
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		err := svc.Delete(ctx, "nonexistent-id")
		is.Error(err)
		var appErr *apperror.AppError
		is.True(errors.As(err, &appErr))
		is.Equal(404, appErr.Code)
	})

	t.Run("fails on generic findByID error", func(t *testing.T) {
		is := assert.New(t)
		dbErr := errors.New("db find error")
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return nil, dbErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		err := svc.Delete(ctx, "id")
		is.ErrorIs(err, dbErr)
	})

	t.Run("fails on repository delete error", func(t *testing.T) {
		is := assert.New(t)
		delErr := errors.New("delete error")
		mockRepo := &mockUserRepo{
			findByIDFunc: func(ctx context.Context, id string) (*models.User, error) {
				return &models.User{ID: "user-1"}, nil
			},
			deleteFunc: func(ctx context.Context, id string) error {
				return delErr
			},
		}
		svc := NewUserService(db, mockRepo, validate)
		err := svc.Delete(ctx, "user-1")
		is.ErrorIs(err, delErr)
	})

	t.Run("successfully deletes user", func(t *testing.T) {
		is := assert.New(t)
		repo := repository.NewUserRepository(db)
		svc := NewUserService(db, repo, validate)

		created, err := svc.Create(ctx, &models.CreateUserRequest{
			Name:     "To Delete",
			Email:    "todelete@example.com",
			Password: "securePassword123",
		})
		require.NoError(t, err)

		err = svc.Delete(ctx, created.ID)
		is.NoError(err)
	})
}
