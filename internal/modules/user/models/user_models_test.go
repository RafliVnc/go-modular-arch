package models

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestToUserResponse(t *testing.T) {
	t.Run("nil user returns nil", func(t *testing.T) {
		is := assert.New(t)
		is.Nil(ToUserResponse(nil))
	})

	t.Run("valid user converts correctly", func(t *testing.T) {
		is := assert.New(t)
		now := time.Now()
		u := &User{
			ID:        "user-123",
			Name:      "John Doe",
			Email:     "john@example.com",
			CreatedAt: now,
			UpdatedAt: now,
		}

		res := ToUserResponse(u)
		is.NotNil(res)
		is.Equal("user-123", res.ID)
		is.Equal("John Doe", res.Name)
		is.Equal("john@example.com", res.Email)
		is.Equal(now, res.CreatedAt)
		is.Equal(now, res.UpdatedAt)
	})
}

func TestToUserResponses(t *testing.T) {
	t.Run("empty slice returns empty slice", func(t *testing.T) {
		is := assert.New(t)
		res := ToUserResponses([]User{})
		is.Empty(res)
	})

	t.Run("converts multiple users", func(t *testing.T) {
		is := assert.New(t)
		users := []User{
			{ID: "1", Name: "Alice", Email: "alice@example.com"},
			{ID: "2", Name: "Bob", Email: "bob@example.com"},
		}

		res := ToUserResponses(users)
		is.Len(res, 2)
		is.Equal("Alice", res[0].Name)
		is.Equal("Bob", res[1].Name)
	})
}

func TestUser_BeforeCreate(t *testing.T) {
	t.Run("generates UUID when ID is empty", func(t *testing.T) {
		is := assert.New(t)
		u := &User{Name: "John"}
		err := u.BeforeCreate(nil)
		is.NoError(err)
		is.NotEmpty(u.ID)
	})

	t.Run("preserves existing ID", func(t *testing.T) {
		is := assert.New(t)
		u := &User{ID: "custom-id-999", Name: "John"}
		err := u.BeforeCreate(nil)
		is.NoError(err)
		is.Equal("custom-id-999", u.ID)
	})
}
