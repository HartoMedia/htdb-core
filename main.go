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
	IsNilable  bool      `json:"isNilable"`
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

	CreateTable(myTable)

	pointerTable, _ := GetTable(myTable.Name)

	table := *pointerTable

	fmt.Println("pre Insert alles")

	InsertEntry(table, map[string]any{
		"id":        uint64(1),
		"name":      "Hans",
		"birthday":  time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local),
		"is_active": true,
		"salary":    1.23,
	})
	entries := []map[string]any{
		{
			"id":        uint64(2),
			"name":      "Martina",
			"birthday":  time.Date(1970, 10, 16, 0, 0, 0, 0, time.Local),
			"is_active": false,
			"salary":    12.3,
		},
		{
			"id":        uint64(3),
			"name":      "Älexandra",
			"birthday":  time.Date(2009, 11, 18, 0, 0, 0, 0, time.Local),
			"is_active": true,
			"salary":    123.0,
		},
		{
			"id":        uint64(4),
			"name":      "",
			"birthday":  time.Date(1960, 4, 8, 11, 11, 11, 11, time.UTC),
			"is_active": true,
			"salary":    1234.0,
		},
		{
			"id":        uint64(5),
			"name":      "Hans Joergen",
			"birthday":  time.Date(2008, 1, 8, 8, 16, 0, 0, time.UTC),
			"is_active": true,
			"salary":    12345.0,
		},
	}

	InsertEntries(table, entries)

	fmt.Println("post Insert alles")

	columns2 := []Column{
		NewColumn(0, "id", UInt, 8, true, true),
		NewColumn(1, "name", String, 10, false),
	}

	myTable2 := TableDbo{Name: "myTable2", Columns: columns2}
	CreateTable(myTable2)

	InsertEntry(myTable2, map[string]any{
		"id":   uint64(1),
		"name": "Hans",
	})
	InsertEntry(myTable2, map[string]any{
		"id":   uint64(2),
		"name": "Martina",
	})

	fmt.Println("SelectTableFull myTable")
	result := SelectTableFull(table)
	DisplayTableResultInTableView(table.Name, result)

	fmt.Println("SelectTableFull myTable2")
	DisplayTableResultInTableView(myTable2.Name, SelectTableFull(myTable2))

	//err := createNewSequence("testSeq", 0, 1)
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}

	//sequenceTable, err := GetTable("sequences")
	//if err != nil {
	//	fmt.Println(err)
	//}
	//
	//testSeqVal, err := getSequence("testSeq")
	//if testSeqVal == nil {
	//	fmt.Println(err)
	//}
	//if sequenceTable != nil {
	//	DisplayTableResultInTableView(sequenceTable.Name, SelectTableFull(*sequenceTable))
	//}

	// Example filter: select entries where salary is greater than 100
	filters := []FilterDbo{
		{
			"name",
			like,
			"a",
		},
	}
	losMapos := SelectEntries(myTable, filters)

	DisplayTableResultInTableView("SelectEntries", losMapos)

	entryBeforeUpdate := SelectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	DisplayTableResultInTableView("before update", entryBeforeUpdate)

	//entryBeforeUpdate[0]["name"] = "Thomas"
	//updateEntries(myTable2, entryBeforeUpdate[0])

	entryAfterUpdate := SelectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	DisplayTableResultInTableView("after update", entryAfterUpdate)

	fmt.Println("-------------------------------")
	fmt.Println()
	fmt.Println()
	fmt.Println()
	fmt.Println()
	fmt.Println()

	everything := SelectTableFull(table)
	DisplayTableResultInTableView("everything", everything)

	deleted := DeleteEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	DisplayTableResultInTableView("deleted", deleted)

	s := SelectEntries(table, []FilterDbo{{"id", equals, uint64(1)}})
	DisplayTableResultInTableView("SelectEntries", s)

	s = SelectTableFull(table)
	DisplayTableResultInTableView("SelectTableFull", s)

	//deletingTable2, err := GetTable("myTable2")
	//if err != nil {
	//	fmt.Println("L194: can not get myTable2", err)
	//}

	_, err := DropTable("myTable2")
	if err != nil {
		fmt.Println("L194: can not drop myTable2", err)
	}

	//fullTable := SelectTableFull(*deletingTable2)

	//DisplayTableResultInTableView("deleting Table 2", fullTable)

}
