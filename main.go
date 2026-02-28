/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"sort"
	"strings"
	"time"
)

// Global DB path
var dbPath string = "./"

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
	dateLayout     = "2006-01-02"
	dateTimeLayout = "2006-01-02 15:04:05"
	ansiGray       = "\x1b[90m"
	ansiReset      = "\x1b[0m"
)

// structs
type Column struct {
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
		NewColumn("id", UInt, 8, true, true),
		NewColumn("name", String, 10, false),
		NewColumn("birthday", Datetime, 8, false),
		NewColumn("is_active", Boolean, 1, true),
		NewColumn("salary", Float, 8, true),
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
		NewColumn("id", UInt, 8, true, true),
		NewColumn("name", String, 10, false),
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

	result := readTableFull(table)
	displayTableResultInTableView(table.Name, result)

	displayTableResultInTableView(myTable2.Name, readTableFull(myTable2))

	err := createNewSequence("testSeq", 0, 1)
	if err != nil {
		fmt.Println(err)
		fmt.Println("----------------")
		return
	}

	sequenceTable, err := getTable("sequences")
	displayTableResultInTableView(sequenceTable.Name, readTableFull(*sequenceTable))
}

func createTable(table TableDbo, createSquenceTable ...bool) {
	createSquenceTableVal := false
	if len(createSquenceTable) > 0 {
		createSquenceTableVal = createSquenceTable[0]
	}

	if table.Name == "sequences" && !createSquenceTableVal {
		fmt.Println("sequences table is reserved")
		return
	}

	//check for sequence table
	if _, err := os.Stat(dbPath + "sequences" + tableDataFileEnding); os.IsNotExist(err) && !createSquenceTableVal {
		createSequenceTable()
	}

	// Table conf setup
	confFileName := dbPath + table.Name + tableConfigFileEnding
	confFile, err := os.Create(confFileName)
	if err != nil {
		fmt.Println(err)
		return
	}
	jsonData, err := TableToJSON(table)
	_, err = confFile.Write([]byte(jsonData))
	if err != nil {
		fmt.Println(err)
		confFile.Close()
		err := os.Remove(confFileName)
		if err != nil {
			return
		}
		return
	}
	confFile.Close()

	// Table data setup
	dataFileName := dbPath + table.Name + tableDataFileEnding
	dateFile, err := os.OpenFile(dataFileName, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		fmt.Println(err)
		err := os.Remove(confFileName)
		if err != nil {
			return
		}
		return
	}

	err = dateFile.Close()
	if err != nil {
		return
	}
}

func addTableEntry(table TableDbo, data map[string]any) {
	tableDataFileName := dbPath + table.Name + tableDataFileEnding
	tableConfFileName := dbPath + table.Name + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		fmt.Println("Error reading file:")
		fmt.Println(err)
		return
	}

	var tableConf TableDbo
	err = json.Unmarshal(tableConfFile, &tableConf)

	columnCount := len(tableConf.Columns)
	dataCount := len(data)
	if columnCount != dataCount {
		log.Fatalln("Column count (%d) does not match data count (%d)", columnCount, dataCount)
	}

	var content []byte

	//for _, entry := range data {
	for _, columname := range tableConf.Columns {
		entryResult := AnyToByteArray(data[columname.Name], int(columname.DataLength))

		content = append(content, entryResult...)
	}

	//}

	dataFile, err := os.OpenFile(tableDataFileName, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Error opening file:")
		fmt.Println(err)
		return
	}

	metaByte := byte(0x01) // Example meta byte, for flags

	entry := append([]byte{metaByte}, content...)

	_, err = dataFile.Write(entry)
	if err != nil {
		fmt.Println("Error writing to file:")
		fmt.Println(err)
		return
	}

	err = dataFile.Close()
	if err != nil {
		fmt.Println(err)
	}

}

func readTableFull(table TableDbo) []map[string]any {
	tableDataFileName := dbPath + table.Name + tableDataFileEnding
	tableConfFileName := dbPath + table.Name + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		fmt.Println("Error reading file:")
		fmt.Println(err)
		return nil
	}

	var tableConf TableDbo

	err = json.Unmarshal(tableConfFile, &tableConf)

	dataFile, err := os.ReadFile(tableDataFileName)
	if err != nil {
		fmt.Println("Error opening file:")
		fmt.Println(err)
		return nil
	}

	// 1. split binary array into entries
	// 2. read entry meta byte
	// 3. read entry content
	// 4. return entry as map

	byteCountPerEntry := 1 // meta byte
	for _, col := range tableConf.Columns {
		byteCountPerEntry += int(col.DataLength)
	}

	var result []map[string]any

	var chunks [][]byte

	for i := 0; i < len(dataFile); i += byteCountPerEntry {
		end := i + byteCountPerEntry

		if end > len(dataFile) {
			//fmt.Println(string(end) + " und " + string(len(dataFile)))
			log.Fatalln("Error reading entries: There are not enough bytes left in the file. The File is corrupt and can not be used by the Database. Fix it manually and never ever thouch those files again. ╚(•⌂•)╝")
			return nil
		}

		chunks = append(chunks, dataFile[i:end])
	}

	for _, chunk := range chunks {
		pointer := uint64(1)
		resultEntry := make(map[string]any)
		for _, col := range tableConf.Columns {
			a := chunk[pointer : col.DataLength+pointer]
			pointer += col.DataLength

			var aVal any

			switch col.Datatype {
			case String:
				aVal = string(bytes.TrimRight(a, "\x00"))
				break
			case UInt:
				aVal = int(binary.BigEndian.Uint64(a))
				break
			case Float:
				floatBits := binary.LittleEndian.Uint64(a)
				aVal = math.Float64frombits(floatBits)
				break
			case Datetime:
				datetime := int64(binary.LittleEndian.Uint64(a))
				aVal = time.Unix(0, datetime)
				break
			case Boolean:
				aVal = ByteArrayToBool(a)
				break
			}

			resultEntry[col.Name] = aVal
		}

		result = append(result, resultEntry)

	}
	return result
}

func displayTableResultInTableView(tableName string, result []map[string]any) {
	if len(result) == 0 {
		fmt.Println("No data to display")
		return
	}

	var columnNames []string
	for colName := range result[0] {
		columnNames = append(columnNames, colName)
	}
	sort.Strings(columnNames)

	colWidths := make(map[string]int)

	for _, col := range columnNames {
		colWidths[col] = len(col)
	}

	for _, row := range result {
		for _, col := range columnNames {
			val := formatTableValue(row[col])
			if len(val) > colWidths[col] {
				colWidths[col] = len(val)
			}
		}
	}

	totalWidth := 1 // starting "+"
	for _, col := range columnNames {
		totalWidth += colWidths[col] + 3 // space + content + space + "|"
	}

	// First seperator with table name
	fmt.Print("+")

	title := " " + tableName + " "
	titleLen := len(title)

	if titleLen > totalWidth-1 {
		title = title[:totalWidth-1]
		titleLen = len(title)
	}

	fmt.Print(title)
	fmt.Print(strings.Repeat("-", totalWidth-1-titleLen))
	fmt.Println()

	printSeparator := func() {
		fmt.Print("+")
		for _, col := range columnNames {
			fmt.Print(strings.Repeat("-", colWidths[col]+2))
			fmt.Print("+")
		}
		fmt.Println()
	}

	// header
	fmt.Print("|")
	for _, col := range columnNames {
		fmt.Printf(" %-*s |", colWidths[col], col)
	}
	fmt.Println()

	printSeparator()

	// content
	for _, row := range result {
		fmt.Print("|")
		for _, col := range columnNames {
			val := formatTableValue(row[col])
			fmt.Printf(" %-*s |", colWidths[col], val)
		}
		fmt.Println()
	}

	printSeparator()
}

func formatTableValue(value any) string {
	if value == nil {
		return makeGray("NULL")
	}

	switch v := value.(type) {
	case *bool:
		if v == nil {
			return makeGray("NULL")
		}
		if *v {
			return "true"
		}
		return "false"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case *time.Time:
		if v == nil {
			return makeGray("NULL")
		}
		return formatTimeValue(*v)
	case time.Time:
		return formatTimeValue(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatTimeValue(v time.Time) string {
	if v.Hour() == 0 && v.Minute() == 0 && v.Second() == 0 {
		return v.Format(dateLayout)
	}

	return v.Format(dateTimeLayout)
}

func makeGray(s string) string {
	return ansiGray + s + ansiReset
}

func TableToJSON(t TableDbo) (string, error) {
	jsonBytes, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func NewColumn(name string, datatype Datatypes, dataLength uint64, isNullable bool, isPk ...bool) Column {
	isPKVal := false
	if len(isPk) > 0 {
		isPKVal = isPk[0]
	}
	return Column{
		Name:       name,
		Datatype:   datatype,
		IsPK:       isPKVal,
		IsNullable: isNullable,
		DataLength: dataLength,
	}
}

func StringToFixedByteArray(s string, length uint64) []byte {
	result := make([]byte, length)
	copy(result, []byte(s))
	return result
}

func (t *TableDbo) GetColumnByName(name string) (*Column, bool) {
	for i := range t.Columns {
		if t.Columns[i].Name == name {
			return &t.Columns[i], true
		}
	}
	return nil, false
}

func ConcatBytes(slices ...[]byte) []byte {
	total := 0
	for _, s := range slices {
		total += len(s)
	}

	result := make([]byte, 0, total)

	for _, s := range slices {
		result = append(result, s...)
	}

	return result
}

func ByteArrayToBool(b []byte) *bool {
	if len(b) == 0 {
		return nil
	}

	switch b[0] {
	case 0xFF:
		v := true
		return &v
	case 0x01:
		v := false
		return &v
	case 0x00:
		return nil
	default:
		return nil
	}
}

func AnyToByteArray(a any, length int) []byte {
	var result []byte
	switch aVal := a.(type) {
	case string:
		result = make([]byte, length)
		result = StringToFixedByteArray(aVal, uint64(length))
		break
	case uint64:
		result = make([]byte, 8)
		binary.BigEndian.PutUint64(result, aVal)
		break
	case float64:
		result = make([]byte, 8)
		salaryBits := math.Float64bits(aVal)
		binary.LittleEndian.PutUint64(result, salaryBits)
	case time.Time:
		result = make([]byte, 8)
		binary.LittleEndian.PutUint64(result, uint64(aVal.UnixNano()))
	case bool:
		isActiveByte := byte(0x00)
		if aVal {
			isActiveByte = byte(0xFF)
		} else {
			isActiveByte = byte(0x01)
		}
		result = []byte{isActiveByte}
	}
	return result
}

func createNewSequence(sequenceName string, startValue uint64, steps uint64) error {
	sequenceTable, err := getTable("sequences")
	if err != nil {
		return fmt.Errorf("could not get sequence table: %s", err)
	}

	addTableEntry(*sequenceTable, map[string]any{
		"sequence_name":  sequenceName,
		"sequence_value": startValue,
		"sequence_steps": steps,
	})
	return nil
}

func getSequence(sequenceName string) (*uint64, error) {
	// I need to make entries editable :-(
	return nil, fmt.Errorf("not implemented yet")
}

func getTable(tableName string) (*TableDbo, error) {
	tableConfFileName := dbPath + tableName + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		return nil, fmt.Errorf("Table does not exist: %s", tableName)
	}

	var tableConf TableDbo

	err = json.Unmarshal(tableConfFile, &tableConf)

	return &tableConf, nil
}

func createSequenceTable() {
	sequenceTable := TableDbo{
		Name: "sequences",
		Columns: []Column{
			NewColumn("sequence_name", String, 255, false, true),
			NewColumn("sequence_value", UInt, 8, false),
			NewColumn("sequence_steps", UInt, 8, false),
		},
	}
	createTable(sequenceTable, true)
}
