package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"erp-internal/internal/pkg/apperror"
)

type simpleValidationStruct struct {
	Email string `validate:"required,email"`
}

type allTagsValidationStruct struct {
	Name     string `validate:"required,min=3,max=10"`
	Email    string `validate:"required,email"`
	Pass     string `validate:"required"`
	Pass2    string `validate:"eqfield=Pass"`
	Diff     string `validate:"nefield=Pass"`
	Age      int    `validate:"gte=18,lte=100"`
	Number   string `validate:"numeric"`
	Username string `validate:"alphanum"`
	UUID     string `validate:"uuid"`
	Custom   string `validate:"customTag"`
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestSuccessResponse(t *testing.T) {
	t.Run("basic success response", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		SuccessResponse(c, http.StatusOK, "success message", "sample data")

		is.Equal(http.StatusOK, w.Code)
		var res WebResponse[string]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("success message", res.Message)
		is.Equal("sample data", res.Data)
		is.Nil(res.Meta)
		is.Empty(res.Token)
	})

	t.Run("success response with WithMeta and WithToken", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		meta := &Metadata{
			Page:       1,
			Limit:      10,
			TotalItems: 100,
			TotalPages: 10,
		}

		SuccessResponse(c, http.StatusCreated, "created", 12345, WithMeta[int](meta), WithToken[int]("jwt-token-xyz"))

		is.Equal(http.StatusCreated, w.Code)
		var res WebResponse[int]
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.True(res.Success)
		is.Equal("created", res.Message)
		is.Equal(12345, res.Data)
		is.NotNil(res.Meta)
		is.Equal(1, res.Meta.Page)
		is.Equal("jwt-token-xyz", res.Token)
	})
}

func TestErrorResponse(t *testing.T) {
	t.Run("renders error response with details", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		details := []ErrorDetails{{Field: "email", Message: "invalid email"}}
		ErrorResponse(c, http.StatusBadRequest, "bad request", details)

		is.Equal(http.StatusBadRequest, w.Code)
		var res WebErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.Equal(http.StatusBadRequest, res.Code)
		is.Equal("bad request", res.Message)
		is.Equal("bad request", res.Error())
		is.Len(res.Details, 1)
		is.Equal("email", res.Details[0].Field)
	})
}

func TestHandleError(t *testing.T) {
	t.Run("nil error does nothing", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		HandleError(c, nil)
		is.Equal(http.StatusOK, w.Code)
	})

	t.Run("handles AppError", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		appErr := apperror.NotFound("entity not found")
		HandleError(c, appErr)

		is.Equal(http.StatusNotFound, w.Code)
		var res WebErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.Equal(http.StatusNotFound, res.Code)
		is.Equal("entity not found", res.Message)
	})

	t.Run("handles ValidationErrors", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		validate := validator.New()
		err := validate.Struct(&simpleValidationStruct{})
		require.Error(t, err)

		HandleError(c, err)

		is.Equal(http.StatusBadRequest, w.Code)
		var res WebErrorResponse
		unmarshalErr := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(unmarshalErr)
		is.Equal("Validation failed", res.Message)
		is.NotEmpty(res.Details)
	})

	t.Run("handles generic fallback error", func(t *testing.T) {
		is := assert.New(t)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		HandleError(c, errors.New("unknown error"))

		is.Equal(http.StatusInternalServerError, w.Code)
		var res WebErrorResponse
		err := json.Unmarshal(w.Body.Bytes(), &res)
		is.NoError(err)
		is.Equal("Internal server error", res.Message)
	})
}

func TestFormatValidationError_Tags(t *testing.T) {
	validate := validator.New()
	err := validate.RegisterValidation("customTag", func(fl validator.FieldLevel) bool {
		return false
	})
	require.NoError(t, err)

	tests := []struct {
		name     string
		input    allTagsValidationStruct
		validate func(t *testing.T, details []ErrorDetails)
	}{
		{
			name: "covers all validator tags",
			input: allTagsValidationStruct{
				Name:     "ab", // min 3
				Email:    "invalid-email",
				Pass:     "secret",
				Pass2:    "not-match", // eqfield
				Diff:     "secret",    // nefield
				Age:      15,          // gte 18
				Number:   "abc",       // numeric
				Username: "user!@#",   // alphanum
				UUID:     "not-uuid",  // uuid
				Custom:   "invalid",   // default tag
			},
			validate: func(t *testing.T, details []ErrorDetails) {
				is := assert.New(t)
				is.NotEmpty(details)
				fields := make(map[string]string)
				for _, d := range details {
					fields[d.Field] = d.Message
				}
				is.Contains(fields, "Name")
				is.Contains(fields, "Email")
				is.Contains(fields, "Pass2")
				is.Contains(fields, "Diff")
				is.Contains(fields, "Age")
				is.Contains(fields, "Number")
				is.Contains(fields, "Username")
				is.Contains(fields, "UUID")
				is.Contains(fields, "Custom")
			},
		},
		{
			name: "covers max and lte tags",
			input: allTagsValidationStruct{
				Name:     "this-name-is-way-too-long-for-max",
				Email:    "valid@mail.com",
				Pass:     "pass",
				Pass2:    "pass",
				Diff:     "different",
				Age:      150, // lte 100
				Number:   "12345",
				Username: "user123",
				UUID:     "550e8400-e29b-41d4-a716-446655440000",
				Custom:   "valid",
			},
			validate: func(t *testing.T, details []ErrorDetails) {
				is := assert.New(t)
				fields := make(map[string]string)
				for _, d := range details {
					fields[d.Field] = d.Message
				}
				is.Contains(fields, "Name")
				is.Contains(fields, "Age")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate.Struct(&tt.input)
			details := FormatValidationError(err)
			tt.validate(t, details)
		})
	}

	t.Run("non-validation error returns general detail", func(t *testing.T) {
		is := assert.New(t)
		details := FormatValidationError(errors.New("custom error"))
		is.Len(details, 1)
		is.Equal("general", details[0].Field)
		is.Equal("custom error", details[0].Message)
	})

	t.Run("nil error returns nil details", func(t *testing.T) {
		is := assert.New(t)
		details := FormatValidationError(nil)
		is.Nil(details)
	})
}
