package config

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestEnv(t *testing.T) {
	t.Run("LoadEnv does not panic", func(t *testing.T) {
		assert.NotPanics(t, func() {
			LoadEnv()
		})
	})

	t.Run("GetEnv returns env or default", func(t *testing.T) {
		is := assert.New(t)
		os.Setenv("TEST_KEY", "custom_val")
		defer os.Unsetenv("TEST_KEY")

		is.Equal("custom_val", GetEnv("TEST_KEY", "default_val"))
		is.Equal("default_val", GetEnv("NON_EXISTENT_KEY", "default_val"))
	})

	t.Run("GetEnvInt handles valid, missing, and invalid values", func(t *testing.T) {
		is := assert.New(t)
		os.Setenv("TEST_INT_VALID", "42")
		os.Setenv("TEST_INT_INVALID", "not-a-number")
		defer func() {
			os.Unsetenv("TEST_INT_VALID")
			os.Unsetenv("TEST_INT_INVALID")
		}()

		is.Equal(42, GetEnvInt("TEST_INT_VALID", 10))
		is.Equal(10, GetEnvInt("TEST_INT_MISSING", 10))
		is.Equal(10, GetEnvInt("TEST_INT_INVALID", 10))
	})

	t.Run("GetEnvBool handles valid, missing, and invalid values", func(t *testing.T) {
		is := assert.New(t)
		os.Setenv("TEST_BOOL_VALID", "true")
		os.Setenv("TEST_BOOL_INVALID", "not-a-boolean")
		defer func() {
			os.Unsetenv("TEST_BOOL_VALID")
			os.Unsetenv("TEST_BOOL_INVALID")
		}()

		is.True(GetEnvBool("TEST_BOOL_VALID", false))
		is.False(GetEnvBool("TEST_BOOL_MISSING", false))
		is.False(GetEnvBool("TEST_BOOL_INVALID", false))
	})
}

func TestNewGin(t *testing.T) {
	t.Run("development mode", func(t *testing.T) {
		is := assert.New(t)
		os.Setenv("APP_ENV", "development")
		defer os.Unsetenv("APP_ENV")

		engine := NewGin()
		is.NotNil(engine)
	})

	t.Run("release mode", func(t *testing.T) {
		is := assert.New(t)
		os.Setenv("APP_ENV", "production")
		defer os.Unsetenv("APP_ENV")

		engine := NewGin()
		is.NotNil(engine)
	})
}

func TestNewValidator(t *testing.T) {
	is := assert.New(t)
	v := NewValidator()
	is.NotNil(v)
}

func TestBootstrap(t *testing.T) {
	is := assert.New(t)
	gin.SetMode(gin.TestMode)
	app := gin.New()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	validator := NewValidator()

	Bootstrap(&BootstrapConfig{
		App:       app,
		DB:        db,
		Validator: validator,
	})

	// Test root health route
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	app.ServeHTTP(w, req)
	is.Equal(http.StatusOK, w.Code)

	// Test api health route
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	app.ServeHTTP(w2, req2)
	is.Equal(http.StatusOK, w2.Code)
}
