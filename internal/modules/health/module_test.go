package health

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNewModule(t *testing.T) {
	is := assert.New(t)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	mod := NewModule(db)
	is.NotNil(mod)
	is.NotNil(mod.Router)
}
