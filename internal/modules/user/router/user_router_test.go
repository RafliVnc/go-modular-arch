package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"erp-internal/internal/modules/user/handler"
	"erp-internal/internal/modules/user/models"
	"erp-internal/internal/modules/user/service"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type dummyUserService struct {
	service.UserService
}

func (d *dummyUserService) FindAll(ctx context.Context, req *models.FindAllUsersRequest) ([]*models.UserResponse, int64, error) {
	return []*models.UserResponse{}, 0, nil
}

func TestUserRouter(t *testing.T) {
	hdl := handler.NewUserHandler(&dummyUserService{})
	rtr := NewUserRouter(hdl)

	is := assert.New(t)
	engine := gin.New()
	api := engine.Group("/api")
	rtr.RegisterRoutes(api)

	// Verify route registrations
	routes := engine.Routes()
	methods := make(map[string]string)
	for _, r := range routes {
		methods[r.Method+" "+r.Path] = r.Handler
	}

	is.Contains(methods, "POST /api/users")
	is.Contains(methods, "GET /api/users")
	is.Contains(methods, "PUT /api/users/:id")
	is.Contains(methods, "DELETE /api/users/:id")

	// Send sample request
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	engine.ServeHTTP(w, req)
	is.Equal(http.StatusOK, w.Code)
}
