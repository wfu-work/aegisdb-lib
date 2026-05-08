package postgres

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	aegisdb "aegisdb-lib"
)

func TestRegisteredFactoryUsesMetricsURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`# HELP pg_up Whether the last scrape succeeded.
# TYPE pg_up gauge
pg_up 1
`))
	}))
	defer server.Close()

	probe, err := aegisdb.NewForTarget(aegisdb.Config{
		Target: aegisdb.Target{
			Type:       "postgres",
			MetricsURL: server.URL,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	report, err := probe.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if report.Status != aegisdb.StatusOK {
		t.Fatalf("report.Status = %q, want %q", report.Status, aegisdb.StatusOK)
	}
}

func TestCollectMetadataWithDB(t *testing.T) {
	db := openTestDB(t)
	server := newMetricsServer(t)

	adapter, err := NewWithDB(Options{MetricsURL: server.URL}, db)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := adapter.CollectMetadata(t.Context(), aegisdb.Target{Type: "postgres"}, aegisdb.LimitConfig{
		MaxSchemas: 10,
		MaxTables:  10,
		MaxColumns: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	summary := aegisdb.SummarizeMetadata(metadata)
	if summary.SchemaCount != 1 || summary.TableCount != 1 || summary.ColumnCount != 2 {
		t.Fatalf("summary = %+v, want 1 schema, 1 table, 2 columns", summary)
	}
	column := metadata.Schemas[0].Tables[0].Columns[1]
	if column.Name != "email" || column.Type != "text" || !column.Nullable {
		t.Fatalf("column = %+v, want nullable email text", column)
	}
}

func TestCollectMetadataTruncatesColumns(t *testing.T) {
	db := openTestDB(t)
	server := newMetricsServer(t)

	adapter, err := NewWithDB(Options{MetricsURL: server.URL}, db)
	if err != nil {
		t.Fatal(err)
	}

	metadata, err := adapter.CollectMetadata(t.Context(), aegisdb.Target{Type: "postgres"}, aegisdb.LimitConfig{
		MaxSchemas: 10,
		MaxTables:  10,
		MaxColumns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	summary := aegisdb.SummarizeMetadata(metadata)
	if summary.ColumnCount != 1 || !summary.Truncated {
		t.Fatalf("summary = %+v, want 1 truncated column", summary)
	}
}

func TestCapabilitiesIncludeMetadataOnlyWithDB(t *testing.T) {
	server := newMetricsServer(t)
	withoutDB, err := New(Options{MetricsURL: server.URL})
	if err != nil {
		t.Fatal(err)
	}
	if withoutDB.Capabilities().Supports(aegisdb.CheckMetadata) {
		t.Fatal("metadata capability is present without db")
	}

	withDB, err := NewWithDB(Options{MetricsURL: server.URL}, openTestDB(t))
	if err != nil {
		t.Fatal(err)
	}
	if !withDB.Capabilities().Supports(aegisdb.CheckMetadata) {
		t.Fatal("metadata capability is missing with db")
	}
}

func TestNewSupportsDirectCollectorDSN(t *testing.T) {
	adapter, err := New(Options{DSN: "postgres://user:pass@127.0.0.1:5432/app?sslmode=disable"})
	if err != nil {
		t.Fatal(err)
	}
	if adapter.Name() != "postgres_exporter" {
		t.Fatalf("adapter.Name() = %q, want postgres_exporter", adapter.Name())
	}
}

var registerTestDriverOnce sync.Once

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	registerTestDriverOnce.Do(func() {
		sql.Register("aegisdb_postgres_test", testDriver{})
	})
	db, err := sql.Open("aegisdb_postgres_test", "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})
	return db
}

func newMetricsServer(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`# HELP pg_up Whether the last scrape succeeded.
# TYPE pg_up gauge
pg_up 1
`))
	}))
	t.Cleanup(server.Close)
	return server
}

type testDriver struct{}

func (testDriver) Open(name string) (driver.Conn, error) {
	return testConn{}, nil
}

type testConn struct{}

func (testConn) Prepare(query string) (driver.Stmt, error) {
	return nil, driver.ErrSkip
}

func (testConn) Close() error {
	return nil
}

func (testConn) Begin() (driver.Tx, error) {
	return nil, driver.ErrSkip
}

func (testConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	switch {
	case strings.Contains(query, "information_schema.schemata"):
		return newTestRows([]string{"schema_name"}, [][]driver.Value{{"public"}}), nil
	case strings.Contains(query, "information_schema.tables"):
		return newTestRows([]string{"table_schema", "table_name", "table_type"}, [][]driver.Value{{"public", "users", "BASE TABLE"}}), nil
	case strings.Contains(query, "information_schema.columns"):
		return newTestRows([]string{"column_name", "data_type", "is_nullable"}, [][]driver.Value{
			{"id", "bigint", "NO"},
			{"email", "text", "YES"},
		}), nil
	default:
		return newTestRows(nil, nil), nil
	}
}

type testRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func newTestRows(columns []string, values [][]driver.Value) *testRows {
	return &testRows{
		columns: columns,
		values:  values,
	}
}

func (r *testRows) Columns() []string {
	return r.columns
}

func (r *testRows) Close() error {
	return nil
}

func (r *testRows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.index])
	r.index++
	return nil
}
