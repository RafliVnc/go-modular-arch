package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestCORSMiddleware_Development(t *testing.T) {
	os.Setenv("APP_ENV", "development")
	defer os.Unsetenv("APP_ENV")

	router := gin.New()
	router.Use(CORSMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	t.Run("development echoes request origin", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		is.Equal("http://localhost:3000", w.Header().Get("Access-Control-Allow-Origin"))
		is.Equal("true", w.Header().Get("Access-Control-Allow-Credentials"))
	})

	t.Run("development sets wildcard when origin is empty", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		is.Equal("*", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("development handles OPTIONS preflight", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "http://localhost:3000")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusNoContent, w.Code)
		is.Equal("86400", w.Header().Get("Access-Control-Max-Age"))
	})
}

func TestCORSMiddleware_Production(t *testing.T) {
	os.Setenv("APP_ENV", "production")
	os.Setenv("CORS_ALLOWED_ORIGINS", "https://erp.internal.com, https://admin.internal.com, ")
	defer func() {
		os.Unsetenv("APP_ENV")
		os.Unsetenv("CORS_ALLOWED_ORIGINS")
	}()

	router := gin.New()
	router.Use(CORSMiddleware())
	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	t.Run("allows whitelisted origin", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "https://erp.internal.com")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		is.Equal("https://erp.internal.com", w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("blocks non-whitelisted origin on GET", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("Origin", "https://malicious.site.com")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
		is.Empty(w.Header().Get("Access-Control-Allow-Origin"))
	})

	t.Run("forbids non-whitelisted origin on OPTIONS preflight", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "https://malicious.site.com")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusForbidden, w.Code)
	})

	t.Run("allows whitelisted origin on OPTIONS preflight", func(t *testing.T) {
		is := assert.New(t)
		req := httptest.NewRequest(http.MethodOptions, "/test", nil)
		req.Header.Set("Origin", "https://admin.internal.com")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		is.Equal(http.StatusNoContent, w.Code)
	})
}
