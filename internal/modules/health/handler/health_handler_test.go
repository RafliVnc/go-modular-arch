package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"erp-internal/internal/modules/health/models"
	"erp-internal/internal/pkg/response"
)

type mockHealthService struct {
	res       *models.HealthResponse
	isHealthy bool
}

func (m *mockHealthService) Check(ctx context.Context) (*models.HealthResponse, bool) {
	return m.res, m.isHealthy
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthHandler_Check(t *testing.T) {
	t.Run("returns 200 OK when healthy", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockHealthService{
			res: &models.HealthResponse{
				Status:    "healthy",
				Timestamp: "2026-08-19T00:00:00Z",
				Services:  map[string]string{"database": "connected"},
			},
			isHealthy: true,
		}
		hdl := NewHealthHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/health", nil)

		hdl.Check(c)

		is.Equal(http.StatusOK, w.Code)
		var res response.WebResponse[models.HealthResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("healthy", res.Data.Status)
	})

	t.Run("returns 503 Service Unavailable when unhealthy", func(t *testing.T) {
		is := assert.New(t)
		mockSvc := &mockHealthService{
			res: &models.HealthResponse{
				Status:    "unhealthy",
				Timestamp: "2026-08-19T00:00:00Z",
				Services:  map[string]string{"database": "disconnected"},
			},
			isHealthy: false,
		}
		hdl := NewHealthHandler(mockSvc)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/health", nil)

		hdl.Check(c)

		is.Equal(http.StatusServiceUnavailable, w.Code)
		var res response.WebResponse[models.HealthResponse]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("unhealthy", res.Data.Status)
	})
}
