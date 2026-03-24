package main

import (
	"math/rand"
	"testing"
	"time"
)

const letterBytes = "qwertzuiopasdfghjklyxcvbnmQWERTZUIOPASDFGHJKLYXCVBNM"

func BenchmarkSelectEntries(b *testing.B) {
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

	for n := 0; n < 100_000; n++ {
		randomName := RandStringBytes(10)
		randomBirthday := RandDate()
		randomBoolean := RandBool()
		randomSalary := rand.Float64()

		addTableEntry(myTable, map[string]any{
			"id":        uint64(n),
			"name":      randomName,
			"birthday":  randomBirthday,
			"is_active": randomBoolean,
			"salary":    randomSalary,
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		filters := []FilterDbo{
			{
				"id",
				gt,
				uint64(90000),
			},
			{
				"id",
				lt,
				uint64(10000),
			},
			{
				"name",
				like,
				"a",
			},
			//{
			//	"name",
			//	like,
			//	"b",
			//},
			//{
			//	"name",
			//	like,
			//	"c",
			//},
		}
		selectEntries(myTable, filters)
	}
}

func BenchmarkSelectTableFull(b *testing.B) {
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

	for n := 0; n < 100_000; n++ {
		randomName := RandStringBytes(10)
		randomBirthday := RandDate()
		randomBoolean := RandBool()
		randomSalary := rand.Float64()

		addTableEntry(myTable, map[string]any{
			"id":        uint64(n),
			"name":      randomName,
			"birthday":  randomBirthday,
			"is_active": randomBoolean,
			"salary":    randomSalary,
		})
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		selectTableFull(myTable)
	}
}

func RandStringBytes(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

func RandDate() time.Time {
	minDate := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	maxDate := time.Date(2070, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	delta := maxDate - minDate

	sec := rand.Int63n(delta) + minDate
	return time.Unix(sec, 0)

}

func RandBool() bool {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(2) == 0
}
