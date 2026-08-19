package pagination

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"erp-internal/internal/pkg/response"
)

type DummyModel struct {
	ID   uint   `gorm:"primaryKey"`
	Name string
}

func TestCalculateMeta(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		limit      int
		totalItems int64
		expected   *response.Metadata
	}{
		{
			name:       "limit zero returns nil",
			page:       1,
			limit:      0,
			totalItems: 50,
			expected:   nil,
		},
		{
			name:       "limit negative returns nil",
			page:       1,
			limit:      -5,
			totalItems: 50,
			expected:   nil,
		},
		{
			name:       "page less than 1 clamped to 1",
			page:       0,
			limit:      10,
			totalItems: 25,
			expected: &response.Metadata{
				Page:       1,
				Limit:      10,
				TotalItems: 25,
				TotalPages: 3,
			},
		},
		{
			name:       "limit greater than 100 clamped to 100",
			page:       1,
			limit:      150,
			totalItems: 250,
			expected: &response.Metadata{
				Page:       1,
				Limit:      100,
				TotalItems: 250,
				TotalPages: 3,
			},
		},
		{
			name:       "total items zero results in totalPages 0",
			page:       1,
			limit:      10,
			totalItems: 0,
			expected: &response.Metadata{
				Page:       1,
				Limit:      10,
				TotalItems: 0,
				TotalPages: 0,
			},
		},
		{
			name:       "exact multiple pages",
			page:       2,
			limit:      10,
			totalItems: 30,
			expected: &response.Metadata{
				Page:       2,
				Limit:      10,
				TotalItems: 30,
				TotalPages: 3,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			got := CalculateMeta(tt.page, tt.limit, tt.totalItems)
			is.Equal(tt.expected, got)
		})
	}
}

func TestGetOffset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		limit    int
		expected int
	}{
		{
			name:     "page < 1 clamps to page 1",
			page:     -1,
			limit:    10,
			expected: 0,
		},
		{
			name:     "page 1",
			page:     1,
			limit:    10,
			expected: 0,
		},
		{
			name:     "page 3 limit 15",
			page:     3,
			limit:    15,
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			is := assert.New(t)
			is.Equal(tt.expected, GetOffset(tt.page, tt.limit))
		})
	}
}

func TestPaginate_GORM(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&DummyModel{})
	require.NoError(t, err)

	// Seed 25 items
	for i := 1; i <= 25; i++ {
		db.Create(&DummyModel{Name: "Item"})
	}

	t.Run("limit <= 0 skips pagination", func(t *testing.T) {
		is := assert.New(t)
		var items []DummyModel
		err := db.Scopes(Paginate(1, 0)).Find(&items).Error
		is.NoError(err)
		is.Len(items, 25)
	})

	t.Run("limit > 100 clamped to 100", func(t *testing.T) {
		is := assert.New(t)
		var items []DummyModel
		err := db.Scopes(Paginate(1, 200)).Find(&items).Error
		is.NoError(err)
		is.Len(items, 25)
	})

	t.Run("page 2 limit 10 returns 10 items", func(t *testing.T) {
		is := assert.New(t)
		var items []DummyModel
		err := db.Scopes(Paginate(2, 10)).Find(&items).Error
		is.NoError(err)
		is.Len(items, 10)
		is.Equal(uint(11), items[0].ID)
	})
}
