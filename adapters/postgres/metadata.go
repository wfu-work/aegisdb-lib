package postgres

import (
	"context"
	"database/sql"
	"fmt"

	aegisdb "aegisdb-lib"
)

type metadataCollector struct {
	db     *sql.DB
	limits aegisdb.LimitConfig
}

func (c metadataCollector) Collect(ctx context.Context) (*aegisdb.Metadata, error) {
	if c.db == nil {
		return nil, fmt.Errorf("postgres metadata collection requires a sql db")
	}
	c.limits = normalizeMetadataLimits(c.limits)

	schemaNames, schemasTruncated, err := c.loadSchemas(ctx)
	if err != nil {
		return nil, err
	}

	metadata := &aegisdb.Metadata{
		Schemas:   make([]aegisdb.SchemaMetadata, 0, len(schemaNames)),
		Truncated: schemasTruncated,
	}
	for _, schemaName := range schemaNames {
		tables, tablesTruncated, err := c.loadTables(ctx, schemaName)
		if err != nil {
			return nil, err
		}
		schema := aegisdb.SchemaMetadata{
			Name:      schemaName,
			Tables:    tables,
			Truncated: tablesTruncated,
		}
		if schema.Truncated {
			metadata.Truncated = true
		}
		metadata.Schemas = append(metadata.Schemas, schema)
	}
	return metadata, nil
}

func normalizeMetadataLimits(limits aegisdb.LimitConfig) aegisdb.LimitConfig {
	defaults := aegisdb.Config{}.WithDefaults().Limits
	if limits.MaxSchemas <= 0 {
		limits.MaxSchemas = defaults.MaxSchemas
	}
	if limits.MaxTables <= 0 {
		limits.MaxTables = defaults.MaxTables
	}
	if limits.MaxColumns <= 0 {
		limits.MaxColumns = defaults.MaxColumns
	}
	return limits
}

func (c metadataCollector) loadSchemas(ctx context.Context) ([]string, bool, error) {
	limit := positiveMetadataLimit(c.limits.MaxSchemas)
	rows, err := c.db.QueryContext(ctx, `
select schema_name
from information_schema.schemata
where schema_name not in ('information_schema', 'pg_catalog')
  and schema_name not like 'pg_toast%'
order by schema_name
limit $1
`, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	schemas := make([]string, 0, limit)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, false, err
		}
		schemas = append(schemas, name)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(schemas) > limit {
		return schemas[:limit], true, nil
	}
	return schemas, false, nil
}

func (c metadataCollector) loadTables(ctx context.Context, schemaName string) ([]aegisdb.TableMetadata, bool, error) {
	limit := positiveMetadataLimit(c.limits.MaxTables)
	rows, err := c.db.QueryContext(ctx, `
select table_schema, table_name, table_type
from information_schema.tables
where table_schema = $1
  and table_type in ('BASE TABLE', 'VIEW')
order by table_name
limit $2
`, schemaName, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	tables := make([]aegisdb.TableMetadata, 0, limit)
	truncated := false
	for rows.Next() {
		var table aegisdb.TableMetadata
		if err := rows.Scan(&table.Schema, &table.Name, &table.Type); err != nil {
			return nil, false, err
		}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(tables) > limit {
		tables = tables[:limit]
		truncated = true
	}

	for i := range tables {
		columns, columnsTruncated, err := c.loadColumns(ctx, tables[i].Schema, tables[i].Name)
		if err != nil {
			return nil, false, err
		}
		tables[i].Columns = columns
		tables[i].Truncated = columnsTruncated
		if columnsTruncated {
			truncated = true
		}
	}
	return tables, truncated, nil
}

func (c metadataCollector) loadColumns(ctx context.Context, schemaName string, tableName string) ([]aegisdb.ColumnMetadata, bool, error) {
	limit := positiveMetadataLimit(c.limits.MaxColumns)
	rows, err := c.db.QueryContext(ctx, `
select column_name, data_type, is_nullable
from information_schema.columns
where table_schema = $1
  and table_name = $2
order by ordinal_position
limit $3
`, schemaName, tableName, limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	columns := make([]aegisdb.ColumnMetadata, 0, limit)
	for rows.Next() {
		var column aegisdb.ColumnMetadata
		var nullable string
		if err := rows.Scan(&column.Name, &column.Type, &nullable); err != nil {
			return nil, false, err
		}
		column.Nullable = nullable == "YES"
		columns = append(columns, column)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(columns) > limit {
		return columns[:limit], true, nil
	}
	return columns, false, nil
}

func positiveMetadataLimit(limit int) int {
	if limit > 0 {
		return limit
	}
	return 1
}
