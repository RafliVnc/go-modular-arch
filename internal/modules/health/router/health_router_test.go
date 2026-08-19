package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"erp-internal/internal/modules/health/handler"
	"erp-internal/internal/modules/health/models"
)

type dummyHealthService struct{}

func (d *dummyHealthService) Check(ctx context.Context) (*models.HealthResponse, bool) {
	return &models.HealthResponse{Status: "healthy"}, true
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthRouter(t *testing.T) {
	svc := &dummyHealthService{}
	hdl := handler.NewHealthHandler(svc)
	rtr := NewHealthRouter(hdl)

	t.Run("RegisterRoutes", func(t *testing.T) {
		is := assert.New(t)
		engine := gin.New()
		api := engine.Group("/api")
		rtr.RegisterRoutes(api)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
		engine.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
	})

	t.Run("RegisterRootRoutes", func(t *testing.T) {
		is := assert.New(t)
		engine := gin.New()
		rtr.RegisterRootRoutes(engine)

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		engine.ServeHTTP(w, req)

		is.Equal(http.StatusOK, w.Code)
	})
}
