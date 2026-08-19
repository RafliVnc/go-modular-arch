//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"erp-internal/internal/config"
	"erp-internal/internal/modules/user/models"
	"erp-internal/internal/pkg/response"
)

func setupTestServer(t *testing.T) (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	app := gin.New()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&models.User{})
	require.NoError(t, err)

	validate := validator.New()

	config.Bootstrap(&config.BootstrapConfig{
		App:       app,
		DB:        db,
		Validator: validate,
	})

	return app, db
}

func TestIntegration_HealthCheck(t *testing.T) {
	app, _ := setupTestServer(t)

	t.Run("GET /health returns 200", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		app.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
	})

	t.Run("GET /api/health returns 200", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		app.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
	})
}

func TestIntegration_UserLifecycle(t *testing.T) {
	app, db := setupTestServer(t)

	var createdUserID string

	t.Run("1. POST /api/users - successfully creates user", func(t *testing.T) {
		is := assert.New(t)
		body, _ := json.Marshal(models.CreateUserRequest{
			Name:     "Integration User",
			Email:    "integration@test.com",
			Password: "securePassword123",
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		app.ServeHTTP(w, req)

		is.Equal(http.StatusCreated, w.Code)
		var res response.WebResponse[models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("Integration User", res.Data.Name)
		is.NotEmpty(res.Data.ID)
		createdUserID = res.Data.ID
	})

	t.Run("2. POST /api/users - returns 409 Conflict on duplicate email", func(t *testing.T) {
		is := assert.New(t)
		body, _ := json.Marshal(models.CreateUserRequest{
			Name:     "Duplicate User",
			Email:    "integration@test.com",
			Password: "securePassword123",
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		app.ServeHTTP(w, req)

		is.Equal(http.StatusConflict, w.Code)
	})

	t.Run("3. POST /api/users - returns 400 Bad Request on validation failure", func(t *testing.T) {
		is := assert.New(t)
		body, _ := json.Marshal(models.CreateUserRequest{
			Name:     "No",
			Email:    "invalid-email",
			Password: "short",
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		app.ServeHTTP(w, req)

		is.Equal(http.StatusBadRequest, w.Code)
	})

	t.Run("4. GET /api/users - returns users with pagination", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/users?page=1&limit=10&search=Integration", nil)
		app.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[[]models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Len(res.Data, 1)
		is.Equal(createdUserID, res.Data[0].ID)
		is.NotNil(res.Meta)
		is.Equal(1, res.Meta.Page)
	})

	t.Run("5. PUT /api/users/:id - updates user", func(t *testing.T) {
		is := assert.New(t)
		body, _ := json.Marshal(models.UpdateUserRequest{
			Name:  "Updated Integration User",
			Email: "updated_integration@test.com",
		})

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPut, "/api/users/"+createdUserID, bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		app.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[models.UserResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("Updated Integration User", res.Data.Name)
		is.Equal("updated_integration@test.com", res.Data.Email)
	})

	t.Run("6. DELETE /api/users/:id - soft deletes user", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/api/users/"+createdUserID, nil)
		app.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)

		// Verify user no longer returned by GET /api/users
		wGet := httptest.NewRecorder()
		reqGet := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		app.ServeHTTP(wGet, reqGet)

		var res response.WebResponse[[]models.UserResponse]
		err := json.Unmarshal(wGet.Body.Bytes(), &res)
		is.NoError(err)
		is.Empty(res.Data)

		// Verify user still exists in database with deleted_at IS NOT NULL
		var user models.User
		err = db.Unscoped().Where("id = ?", createdUserID).First(&user).Error
		is.NoError(err)
		is.True(user.DeletedAt.Valid)
	})
}
