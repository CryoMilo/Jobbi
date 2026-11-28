package store

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("JOBBI_TEST_DSN")
	if dsn == "" {
		t.Fatal("JOBBI_TEST_DSN not set; run via `make test-api`")
	}
	return dsn
}

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("mysql", testDSN(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
