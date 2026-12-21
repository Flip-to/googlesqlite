package googlesqlite_test

import (
	"fmt"
	"testing"
)

// TestDropRecreateKeepsEveryTableResolvable: DROP rebuilds the catalog, and the per-catalog table
// name cache behind existsTable (internal/catalog.go) must be rebuilt with it. A stale entry would
// make a re-created table look "already registered", skip its AddTable2, and the next query would
// fail with "Table not found".
func TestDropRecreateKeepsEveryTableResolvable(t *testing.T) {
	t.Parallel()
	db, ctx := openGapsDB(t)
	mustExecGaps(t, ctx, db,
		"CREATE TABLE `p.a.keep` (id INT64)",
		"INSERT INTO `p.a.keep` (id) VALUES (1)",
		"CREATE TABLE `p.b.other` (id INT64)",
		"INSERT INTO `p.b.other` (id) VALUES (2)",
	)
	count := func(table string) (n int) {
		t.Helper()
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM `"+table+"`").Scan(&n); err != nil {
			t.Fatalf("%s: %v", table, err)
		}
		return n
	}
	for i := 0; i < 5; i++ {
		mustExecGaps(t, ctx, db,
			"CREATE TABLE `p.a.churn` (id INT64)",
			fmt.Sprintf("INSERT INTO `p.a.churn` (id) VALUES (%d)", i),
		)
		if got := count("p.a.churn"); got != 1 {
			t.Fatalf("round %d: re-created table has %d rows, want 1", i, got)
		}
		mustExecGaps(t, ctx, db, "DROP TABLE `p.a.churn`")
		if _, err := db.QueryContext(ctx, "SELECT COUNT(*) FROM `p.a.churn`"); err == nil {
			t.Fatalf("round %d: a dropped table still resolves", i)
		}
		if got := count("p.a.keep"); got != 1 {
			t.Fatalf("round %d: a surviving table lost its rows: %d", i, got)
		}
		if got := count("p.b.other"); got != 1 {
			t.Fatalf("round %d: a surviving table in another dataset lost its rows: %d", i, got)
		}
	}
}
