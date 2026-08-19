package apperror

import (
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppError_Constructors(t *testing.T) {
	tests := []struct {
		name         string
		err          *AppError
		expectedCode int
		expectedMsg  string
	}{
		{
			name:         "New",
			err:          New(http.StatusTeapot, "I'm a teapot"),
			expectedCode: http.StatusTeapot,
			expectedMsg:  "I'm a teapot",
		},
		{
			name:         "BadRequest",
			err:          BadRequest("invalid parameter"),
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "invalid parameter",
		},
		{
			name:         "Unauthorized",
			err:          Unauthorized("missing token"),
			expectedCode: http.StatusUnauthorized,
			expectedMsg:  "missing token",
		},
		{
			name:         "Forbidden",
			err:          Forbidden("access denied"),
			expectedCode: http.StatusForbidden,
			expectedMsg:  "access denied",
		},
		{
			name:         "NotFound",
			err:          NotFound("user not found"),
			expectedCode: http.StatusNotFound,
			expectedMsg:  "user not found",
		},
		{
			name:         "Conflict",
			err:          Conflict("email exists"),
			expectedCode: http.StatusConflict,
			expectedMsg:  "email exists",
		},
		{
			name:         "Internal with non-nil error",
			err:          Internal(errors.New("db connection failed")),
			expectedCode: http.StatusInternalServerError,
			expectedMsg:  "Internal server error",
		},
		{
			name:         "Internal with nil error",
			err:          Internal(nil),
			expectedCode: http.StatusInternalServerError,
			expectedMsg:  "Internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			is.Equal(tt.expectedCode, tt.err.Code)
			is.Equal(tt.expectedMsg, tt.err.Message)
		})
	}
}

func TestAppError_Error(t *testing.T) {
	tests := []struct {
		name     string
		err      *AppError
		expected string
	}{
		{
			name:     "with Message",
			err:      &AppError{Message: "custom message"},
			expected: "custom message",
		},
		{
			name:     "with empty Message and Err set",
			err:      &AppError{Err: errors.New("underlying error")},
			expected: "underlying error",
		},
		{
			name:     "with empty Message and nil Err",
			err:      &AppError{},
			expected: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			is.Equal(tt.expected, tt.err.Error())
		})
	}
}

func TestAppError_Unwrap(t *testing.T) {
	underlying := errors.New("original root error")
	appErr := Internal(underlying)

	is := assert.New(t)
	is.Equal(underlying, appErr.Unwrap())
	is.True(errors.Is(appErr, underlying))
}
