// Package pool tests pool management.
// [traces-to: ALL]
package pool

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewManager_Creation(t *testing.T) {
	mgr := NewManager("postgres://localhost:5432/test?sslmode=disable")
	assert.NotNil(t, mgr)
	assert.NotNil(t, mgr.pools)
}

func TestManager_GetPool_NotExist(t *testing.T) {
	mgr := NewManager("postgres://localhost:5432/test?sslmode=disable")
	_, err := mgr.GetPool(nil, "nonexistent")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no pool for database")
}

func TestManager_Close_Empty(t *testing.T) {
	mgr := NewManager("postgres://localhost:5432/test?sslmode=disable")
	// Should not panic with empty pool map
	mgr.Close()
}

func TestManager_DSNForDatabase_URLStyle(t *testing.T) {
	mgr := NewManager("postgres://user:pass@localhost:5432/original?sslmode=disable")
	dsn := mgr.dsnForDatabase("new_db")
	assert.Contains(t, dsn, "new_db")
	assert.Contains(t, dsn, "sslmode=disable")
	assert.NotContains(t, dsn, "original")
}

func TestManager_DSNForDatabase_URLStyleNoQuery(t *testing.T) {
	mgr := NewManager("postgres://user:pass@localhost:5432/original")
	dsn := mgr.dsnForDatabase("new_db")
	assert.Contains(t, dsn, "new_db")
	assert.NotContains(t, dsn, "original")
}

func TestManager_DSNForDatabase_KVStyle(t *testing.T) {
	mgr := NewManager("host=localhost dbname=original user=postgres")
	dsn := mgr.dsnForDatabase("new_db")
	assert.Contains(t, dsn, "dbname=new_db")
	assert.NotContains(t, dsn, "dbname=original")
}
