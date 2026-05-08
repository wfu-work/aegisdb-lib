package model

type Metadata struct {
	Schemas   []SchemaMetadata `json:"schemas,omitempty"`
	Truncated bool             `json:"truncated"`
}

type SchemaMetadata struct {
	Name      string          `json:"name"`
	Tables    []TableMetadata `json:"tables,omitempty"`
	Truncated bool            `json:"truncated"`
}

type TableMetadata struct {
	Schema    string           `json:"schema,omitempty"`
	Name      string           `json:"name"`
	Type      string           `json:"type,omitempty"`
	Columns   []ColumnMetadata `json:"columns,omitempty"`
	Truncated bool             `json:"truncated"`
}

type ColumnMetadata struct {
	Name     string `json:"name"`
	Type     string `json:"type,omitempty"`
	Nullable bool   `json:"nullable"`
}

type MetadataSummary struct {
	SchemaCount int  `json:"schema_count"`
	TableCount  int  `json:"table_count"`
	ColumnCount int  `json:"column_count"`
	Truncated   bool `json:"truncated"`
}

func SummarizeMetadata(metadata *Metadata) MetadataSummary {
	if metadata == nil {
		return MetadataSummary{}
	}
	summary := MetadataSummary{
		SchemaCount: len(metadata.Schemas),
		Truncated:   metadata.Truncated,
	}
	for _, schema := range metadata.Schemas {
		if schema.Truncated {
			summary.Truncated = true
		}
		summary.TableCount += len(schema.Tables)
		for _, table := range schema.Tables {
			if table.Truncated {
				summary.Truncated = true
			}
			summary.ColumnCount += len(table.Columns)
		}
	}
	return summary
}

func ApplyMetadataLimits(metadata *Metadata, limits LimitConfig) (*Metadata, bool) {
	if metadata == nil {
		return nil, false
	}
	truncated := metadata.Truncated
	limited := &Metadata{
		Schemas:   make([]SchemaMetadata, 0, len(metadata.Schemas)),
		Truncated: metadata.Truncated,
	}

	maxSchemas := positiveLimit(limits.MaxSchemas, len(metadata.Schemas))
	for schemaIndex, schema := range metadata.Schemas {
		if schemaIndex >= maxSchemas {
			truncated = true
			break
		}
		limitedSchema := SchemaMetadata{
			Name:      schema.Name,
			Tables:    make([]TableMetadata, 0, len(schema.Tables)),
			Truncated: schema.Truncated,
		}

		maxTables := positiveLimit(limits.MaxTables, len(schema.Tables))
		for tableIndex, table := range schema.Tables {
			if tableIndex >= maxTables {
				truncated = true
				limitedSchema.Truncated = true
				break
			}
			limitedTable := TableMetadata{
				Schema:    table.Schema,
				Name:      table.Name,
				Type:      table.Type,
				Columns:   make([]ColumnMetadata, 0, len(table.Columns)),
				Truncated: table.Truncated,
			}

			maxColumns := positiveLimit(limits.MaxColumns, len(table.Columns))
			for columnIndex, column := range table.Columns {
				if columnIndex >= maxColumns {
					truncated = true
					limitedTable.Truncated = true
					break
				}
				limitedTable.Columns = append(limitedTable.Columns, column)
			}
			if limitedTable.Truncated {
				limitedSchema.Truncated = true
			}
			limitedSchema.Tables = append(limitedSchema.Tables, limitedTable)
		}
		if limitedSchema.Truncated {
			truncated = true
		}
		limited.Schemas = append(limited.Schemas, limitedSchema)
	}
	limited.Truncated = truncated
	return limited, truncated
}

func positiveLimit(limit int, fallback int) int {
	if limit > 0 {
		return limit
	}
	return fallback
}
