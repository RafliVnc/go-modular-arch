package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"erp-internal/internal/modules/user/models"
	"erp-internal/internal/pkg/response"
)

type mockUserService struct {
	createFunc  func(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error)
	findAllFunc func(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error)
	updateFunc  func(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.UserResponse, error)
	deleteFunc  func(ctx context.Context, id string) error
}

func (m *mockUserService) Create(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
	if m.createFunc != nil {
		return m.createFunc(ctx, req)
	}
	return nil, nil
}

func (m *mockUserService) FindAll(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error) {
	if m.findAllFunc != nil {
		return m.findAllFunc(ctx, req)
	}
	return nil, 0, nil
}

func (m *mockUserService) Update(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.UserResponse, error) {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, id, req)
	}
	return nil, nil
}

func (m *mockUserService) Delete(ctx context.Context, id string) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestUserHandler_Create(t *testing.T) {
	t.Run("fails on invalid JSON body", func(t *testing.T) {
		is := assert.New(t)
		hdl := NewUserHandler(&mockUserService{})

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString("{invalid-json"))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Create(c)

		is.Equal(http.StatusBadRequest, w.Code)
	})

	t.Run("handles service error", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			createFunc: func(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
				return nil, errors.New("database failure")
			},
		}
		hdl := NewUserHandler(mockSvc)

		body, _ := json.Marshal(models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "securePassword123",
		})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Create(c)

		is.Equal(http.StatusInternalServerError, w.Code)
	})

	t.Run("successfully creates user", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			createFunc: func(ctx context.Context, req *models.CreateUserRequest) (*models.UserResponse, error) {
				return &models.UserResponse{
					ID:    "user-1",
					Name:  req.Name,
					Email: req.Email,
				}, nil
			},
		}
		hdl := NewUserHandler(mockSvc)

		body, _ := json.Marshal(models.CreateUserRequest{
			Name:     "John Doe",
			Email:    "john@example.com",
			Password: "securePassword123",
		})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Create(c)

		is.Equal(http.StatusCreated, w.Code)
		var res response.WebResponse[models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("user-1", res.Data.ID)
	})
}

func TestUserHandler_FindAll(t *testing.T) {
	t.Run("handles service error", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			findAllFunc: func(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error) {
				return nil, 0, errors.New("query error")
			},
		}
		hdl := NewUserHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/users", nil)

		hdl.FindAll(c)

		is.Equal(http.StatusInternalServerError, w.Code)
	})

	t.Run("successfully returns users with pagination metadata", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			findAllFunc: func(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error) {
				return []*models.UserResponse{{ID: "1", Name: "Alice"}}, 1, nil
			},
		}
		hdl := NewUserHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/users?page=1&limit=10", nil)

		hdl.FindAll(c)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[[]*models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.NotNil(res.Meta)
		is.Equal(1, res.Meta.Page)
	})

	t.Run("successfully returns users without pagination metadata when limit is omitted", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			findAllFunc: func(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error) {
				return []*models.UserResponse{{ID: "1", Name: "Alice"}}, 1, nil
			},
		}
		hdl := NewUserHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/users", nil)

		hdl.FindAll(c)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[[]*models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Nil(res.Meta)
	})
}

func TestUserHandler_Update(t *testing.T) {
	t.Run("fails on invalid JSON body", func(t *testing.T) {
		is := assert.New(t)
		hdl := NewUserHandler(&mockUserService{})

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Request = httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewBufferString("{invalid"))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Update(c)

		is.Equal(http.StatusBadRequest, w.Code)
	})

	t.Run("handles service error", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			updateFunc: func(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.UserResponse, error) {
				return nil, errors.New("update failed")
			},
		}
		hdl := NewUserHandler(mockSvc)

		body, _ := json.Marshal(models.UpdateUserRequest{Name: "Jane", Email: "jane@mail.com"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Request = httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Update(c)

		is.Equal(http.StatusInternalServerError, w.Code)
	})

	t.Run("successfully updates user", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			updateFunc: func(ctx context.Context, id string, req *models.UpdateUserRequest) (*models.UserResponse, error) {
				return &models.UserResponse{
					ID:    id,
					Name:  req.Name,
					Email: req.Email,
				}, nil
			},
		}
		hdl := NewUserHandler(mockSvc)

		body, _ := json.Marshal(models.UpdateUserRequest{Name: "Jane", Email: "jane@mail.com"})
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Request = httptest.NewRequest(http.MethodPut, "/users/1", bytes.NewBuffer(body))
		c.Request.Header.Set("Content-Type", "application/json")

		hdl.Update(c)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("Jane", res.Data.Name)
	})
}

func TestUserHandler_Delete(t *testing.T) {
	t.Run("handles service error", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			deleteFunc: func(ctx context.Context, id string) error {
				return errors.New("cannot delete")
			},
		}
		hdl := NewUserHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Request = httptest.NewRequest(http.MethodDelete, "/users/1", nil)

		hdl.Delete(c)

		is.Equal(http.StatusInternalServerError, w.Code)
	})

	t.Run("successfully deletes user", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockUserService{
			deleteFunc: func(ctx context.Context, id string) error {
				return nil
			},
		}
		hdl := NewUserHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "1"}}
		c.Request = httptest.NewRequest(http.MethodDelete, "/users/1", nil)

		hdl.Delete(c)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[any]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
	})
}
