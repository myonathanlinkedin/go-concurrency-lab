package main

import (
	"fmt"
)

// Row represents a single record as a map from column name to string value.
type Row map[string]string

// Table holds rows and schema information.
type Table struct {
	Name    string
	Columns []string
	rows    []Row
}

// NewTable creates a new Table with the given name and columns.
func NewTable(name string, columns []string) *Table {
	return &Table{
		Name:    name,
		Columns: columns,
		rows:    make([]Row, 0),
	}
}

// Insert adds a new row to the table. Missing columns are ignored; extra columns are stored.
func (t *Table) Insert(values map[string]string) {
	row := make(Row)
	for _, col := range t.Columns {
		if v, ok := values[col]; ok {
			row[col] = v
		}
	}
	// Store any additional columns as well.
	for k, v := range values {
		if _, exists := row[k]; !exists {
			row[k] = v
		}
	}
	t.rows = append(t.rows, row)
}

// Query returns rows that match all key/value pairs in filter.
// An empty filter matches all rows.
func (t *Table) Query(filter map[string]string) []Row {
	if len(filter) == 0 {
		// Return a copy to avoid external mutation.
		cpy := make([]Row, len(t.rows))
		copy(cpy, t.rows)
		return cpy
	}
	matched := make([]Row, 0)
	for _, r := range t.rows {
		ok := true
		for k, v := range filter {
			if rv, exists := r[k]; !exists || rv != v {
				ok = false
				break
			}
		}
		if ok {
			matched = append(matched, r)
		}
	}
	return matched
}

// Database represents an autonomous data source with multiple tables.
type Database struct {
	Name   string
	tables map[string]*Table
}

// NewDatabase creates a new Database instance.
func NewDatabase(name string) *Database {
	return &Database{
		Name:   name,
		tables: make(map[string]*Table),
	}
}

// AddTable registers a table within the database.
func (db *Database) AddTable(t *Table) {
	db.tables[t.Name] = t
}

// GetTable retrieves a table by name; returns nil if not present.
func (db *Database) GetTable(name string) *Table {
	if t, ok := db.tables[name]; ok {
		return t
	}
	return nil
}

// FederatedEngine coordinates queries across multiple autonomous databases.
type FederatedEngine struct {
	databases map[string]*Database
}

// NewFederatedEngine constructs an empty engine.
func NewFederatedEngine() *FederatedEngine {
	return &FederatedEngine{
		databases: make(map[string]*Database),
	}
}

// Register adds a new autonomous database to the federation.
func (fe *FederatedEngine) Register(db *Database) {
	fe.databases[db.Name] = db
}

// Query searches for a table with the given name across all registered databases,
// applies the filter, and merges results. If the table does not exist in any database,
// returns an empty slice.
func (fe *FederatedEngine) Query(tableName string, filter map[string]string) []Row {
	merged := make([]Row, 0)
	for _, db := range fe.databases {
		if tbl := db.GetTable(tableName); tbl != nil {
			rows := tbl.Query(filter)
			merged = append(merged, rows...)
		}
	}
	return merged
}

// Project selects a subset of columns from each row. Missing columns yield empty strings.
func Project(rows []Row, cols []string) []Row {
	if len(cols) == 0 {
		// No projection requested; return rows as‑is (shallow copy).
		cpy := make([]Row, len(rows))
		copy(cpy, rows)
		return cpy
	}
	proj := make([]Row, len(rows))
	for i, r := range rows {
		newRow := make(Row)
		for _, c := range cols {
			if v, ok := r[c]; ok {
				newRow[c] = v
			} else {
				newRow[c] = ""
			}
		}
		proj[i] = newRow
	}
	return proj
}

// SimpleSelect parses a very limited SELECT statement and executes it via the engine.
// Supported syntax: SELECT col1,col2 FROM table [WHERE colX=valX]
// Returns projected rows or panics on malformed input.
func SimpleSelect(fe *FederatedEngine, stmt string) []Row {
	var colsPart, tablePart, wherePart string
	// Basic parsing without full lexer.
	_, err := fmt.Sscanf(stmt, "SELECT %s FROM %s WHERE %s", &colsPart, &tablePart, &wherePart)
	if err != nil {
		// Try without WHERE.
		_, err2 := fmt.Sscanf(stmt, "SELECT %s FROM %s", &colsPart, &tablePart)
		if err2 != nil {
			panic(fmt.Sprintf("failed to parse statement: %v", err))
		}
		wherePart = ""
	}
	// colsPart may contain commas.
	cols := splitAndTrim(colsPart, ",")
	table := tablePart

	filter := make(map[string]string)
	if wherePart != "" {
		kv := splitAndTrim(wherePart, "=")
		if len(kv) != 2 {
			panic("WHERE clause must be of form column=value")
		}
		filter[kv[0]] = kv[1]
	}
	rows := fe.Query(table, filter)
	return Project(rows, cols)
}

// splitAndTrim splits s by sep and trims spaces from each token.
func splitAndTrim(s, sep string) []string {
	raw := make([]string, 0)
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || string(s[i]) == sep {
			token := s[start:i]
			// Trim spaces.
			for len(token) > 0 && token[0] == ' ' {
				token = token[1:]
			}
			for len(token) > 0 && token[len(token)-1] == ' ' {
				token = token[:len(token)-1]
			}
			raw = append(raw, token)
			start = i + 1
		}
	}
	return raw
}
