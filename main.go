/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"fmt"
	"time"
)

// Global DB path
var dbPath = "./"

// File endings
const (
	tableConfigFileEnding = ".confhtdb"
	tableDataFileEnding   = ".htdb"
)

// datatypes
type Datatypes int64

const (
	String Datatypes = iota
	UInt
	Float
	Datetime
	Boolean
)

// other consts
const (
	dateLayout         = "2006-01-02"
	dateTimeLayout     = "2006-01-02 15:04:05"
	dateTimeNanoLayout = "2006-01-02 15:04:05.000000000"
)

// structs
type Column struct {
	Id         uint64    `json:"id"`
	Name       string    `json:"name"`
	Datatype   Datatypes `json:"datatype"`
	IsPK       bool      `json:"isPK"`
	IsNullable bool      `json:"isNullable"`
	DataLength uint64    `json:"dataLength"`
}

type TableDbo struct {
	Name    string   `json:"name"`
	Columns []Column `json:"columns"`
}

func main() {

	dbPath = "./mydb/"

	columns := []Column{
		NewColumn(0, "id", UInt, 8, true, true),
		NewColumn(1, "name", String, 10, false),
		NewColumn(2, "birthday", Datetime, 8, false),
		NewColumn(3, "is_active", Boolean, 1, true),
		NewColumn(4, "salary", Float, 8, true),
	}
	myTable := TableDbo{Name: "myTable", Columns: columns}

	createTable(myTable)

	pointerTable, _ := getTable(myTable.Name)

	table := *pointerTable

	addTableEntry(table, map[string]any{
		"id":        uint64(1),
		"name":      "Hans",
		"birthday":  time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local),
		"is_active": true,
		"salary":    1.23,
	})
	addTableEntry(table, map[string]any{
		"id":        uint64(2),
		"name":      "Martina",
		"birthday":  time.Date(1970, 10, 16, 0, 0, 0, 0, time.Local),
		"is_active": false,
		"salary":    12.3,
	})
	addTableEntry(table, map[string]any{
		"id":        uint64(3),
		"name":      "Älexandra",
		"birthday":  time.Date(2009, 11, 18, 0, 0, 0, 0, time.Local),
		"is_active": true,
		"salary":    123.0,
	})
	addTableEntry(table, map[string]any{
		"id":        uint64(4),
		"name":      "",
		"birthday":  time.Date(1960, 4, 8, 11, 11, 11, 11, time.UTC),
		"is_active": true,
		"salary":    1234.0,
	})
	addTableEntry(table, map[string]any{
		"id":        uint64(5),
		"name":      "Hans Joergen",
		"birthday":  time.Date(2008, 1, 8, 8, 16, 0, 0, time.UTC),
		"is_active": true,
		"salary":    12345.0,
	})

	columns2 := []Column{
		NewColumn(0, "id", UInt, 8, true, true),
		NewColumn(1, "name", String, 10, false),
	}
	myTable2 := TableDbo{Name: "myTable2", Columns: columns2}
	createTable(myTable2)

	addTableEntry(myTable2, map[string]any{
		"id":   uint64(1),
		"name": "Hans",
	})
	addTableEntry(myTable2, map[string]any{
		"id":   uint64(2),
		"name": "Martina",
	})

	result := selectTableFull(table)
	displayTableResultInTableView(table.Name, result)

	displayTableResultInTableView(myTable2.Name, selectTableFull(myTable2))

	//err := createNewSequence("testSeq", 0, 1)
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}

	//sequenceTable, err := getTable("sequences")
	//if err != nil {
	//	fmt.Println(err)
	//}
	//
	//testSeqVal, err := getSequence("testSeq")
	//if testSeqVal == nil {
	//	fmt.Println(err)
	//}
	//if sequenceTable != nil {
	//	displayTableResultInTableView(sequenceTable.Name, selectTableFull(*sequenceTable))
	//}

	// Example filter: select entries where salary is greater than 100
	filters := []FilterDbo{
		{
			"name",
			like,
			"a",
		},
	}
	losMapos := selectEntries(myTable, filters)

	displayTableResultInTableView("selectEntries", losMapos)

	entryBeforeUpdate := selectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	displayTableResultInTableView("before update", entryBeforeUpdate)

	//entryBeforeUpdate[0]["name"] = "Thomas"
	//updateEntries(myTable2, entryBeforeUpdate[0])

	entryAfterUpdate := selectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	displayTableResultInTableView("after update", entryAfterUpdate)

	fmt.Println("-------------------------------")
	fmt.Println()
	fmt.Println()
	fmt.Println()
	fmt.Println()
	fmt.Println()

	everything := selectTableFull(table)
	displayTableResultInTableView("everything", everything)

	deleted := deleteEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	displayTableResultInTableView("deleted", deleted)

	s := selectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	displayTableResultInTableView("selectEntries", s)

	s = selectTableFull(table)
	displayTableResultInTableView("selectTableFull", s)
}
