package main

import (
	"fmt"
)

func main() {
	// Create first autonomous database.
	db1 := NewDatabase("db1")
	empTable1 := NewTable("employees", []string{"id", "name", "dept"})
	empTable1.Insert(map[string]string{"id": "1", "name": "Alice", "dept": "HR"})
	empTable1.Insert(map[string]string{"id": "2", "name": "Bob", "dept": "Engineering"})
	db1.AddTable(empTable1)

	// Create second autonomous database with overlapping table name.
	db2 := NewDatabase("db2")
	empTable2 := NewTable("employees", []string{"id", "name", "dept"})
	empTable2.Insert(map[string]string{"id": "3", "name": "Carol", "dept": "HR"})
	empTable2.Insert(map[string]string{"id": "4", "name": "Dave", "dept": "Marketing"})
	db2.AddTable(empTable2)

	// Register databases in federated engine.
	engine := NewFederatedEngine()
	engine.Register(db1)
	engine.Register(db2)

	// Test 1: Simple select all columns, no filter.
	rows := engine.Query("employees", nil)
	if len(rows) != 4 {
		panic(fmt.Sprintf("expected 4 rows, got %d", len(rows)))
	}
	// Verify presence of a known row.
	found := false
	for _, r := range rows {
		if r["name"] == "Alice" && r["dept"] == "HR" {
			found = true
			break
		}
	}
	if !found {
		panic("row for Alice not found")
	}

	// Test 2: Filter by department = HR.
	filter := map[string]string{"dept": "HR"}
	hrRows := engine.Query("employees", filter)
	if len(hrRows) != 2 {
		panic(fmt.Sprintf("expected 2 HR rows, got %d", len(hrRows)))
	}
	// Ensure both HR employees are present.
	expected := map[string]bool{"Alice": false, "Carol": false}
	for _, r := range hrRows {
		if _, ok := expected[r["name"]]; ok {
			expected[r["name"]] = true
		}
	}
	for name, seen := range expected {
		if !seen {
			panic(fmt.Sprintf("expected HR employee %s missing", name))
		}
	}

	// Test 3: Projection using SimpleSelect.
	stmt := "SELECT id,name FROM employees WHERE dept=Engineering"
	projRows := SimpleSelect(engine, stmt)
	if len(projRows) != 1 {
		panic(fmt.Sprintf("expected 1 row from projection, got %d", len(projRows)))
	}
	if projRows[0]["id"] != "2" || projRows[0]["name"] != "Bob" {
		panic(fmt.Sprintf("projection returned wrong data: %+v", projRows[0]))
	}
	// Ensure missing column yields empty string.
	if projRows[0]["dept"] != "" {
		panic("expected missing column 'dept' to be empty string")
	}

	// Test 4: Query non‑existent table returns empty slice.
	empty := engine.Query("nonexistent", nil)
	if len(empty) != 0 {
		panic("expected empty result for nonexistent table")
	}

	// Test 5: SimpleSelect without WHERE clause.
	stmt2 := "SELECT id,dept FROM employees"
	allRows := SimpleSelect(engine, stmt2)
	if len(allRows) != 4 {
		panic(fmt.Sprintf("expected 4 rows from SELECT without WHERE, got %d", len(allRows)))
	}
	// Verify that projection includes correct columns.
	for _, r := range allRows {
		if _, ok := r["id"]; !ok {
			panic("projected row missing 'id'")
		}
		if _, ok := r["dept"]; !ok {
			panic("projected row missing 'dept'")
		}
		if _, ok := r["name"]; ok {
			panic("projected row should not contain 'name'")
		}
	}

	fmt.Println("All federated engine tests passed.")
}
