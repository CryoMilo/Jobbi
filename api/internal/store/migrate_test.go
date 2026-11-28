package store

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

var tables = []string{"users", "sessions", "profiles", "honesty_rules", "jobs", "tailorings"}

func TestMigrateUpDown(t *testing.T) {
	dsn := testDSN(t)
	require.NoError(t, Migrate(dsn))
	db := openTestDB(t)
	for _, tbl := range tables {
		var n int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE() AND table_name = ?`, tbl).Scan(&n))
		require.Equal(t, 1, n, "table %s", tbl)
	}
	require.NoError(t, MigrateDown(dsn))
	require.NoError(t, Migrate(dsn))
}

func TestNoKeyColumns(t *testing.T) {
	require.NoError(t, Migrate(testDSN(t)))
	db := openTestDB(t)
	rows, err := db.Query(`SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations'`)
	require.NoError(t, err)
	defer rows.Close()
	re := regexp.MustCompile(`(?i)key|token`)
	for rows.Next() {
		var tbl, col string
		require.NoError(t, rows.Scan(&tbl, &col))
		if tbl == "sessions" && col == "token_hash" {
			continue
		}
		require.False(t, re.MatchString(col), "column %s.%s looks like it stores a key", tbl, col)
	}
}
