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
	"strconv"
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

type tableDbo struct {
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
	myTable := tableDbo{Name: "myTable", Columns: columns}

	fmt.Println(myTable)
	createTable(myTable)

	fmt.Println("----------")

	addMyTableEntry(myTable, 1, "Hans", time.Date(1970, 1, 1, 0, 0, 0, 0, time.Local), true, 1.23)
	addMyTableEntry(myTable, 2, "Martina", time.Date(1970, 10, 16, 0, 0, 0, 0, time.Local), false, 12.3)
	addMyTableEntry(myTable, 3, "Älexandra", time.Date(2009, 11, 18, 0, 0, 0, 0, time.Local), true, 123.0)
	addMyTableEntry(myTable, 4, "", time.Date(1960, 4, 8, 11, 11, 11, 11, time.UTC), true, 1234.0)
	addMyTableEntry(myTable, 5, "Hans Joergen", time.Date(2008, 1, 8, 8, 16, 0, 0, time.UTC), true, 12345.0)

	result := readMyTableFull(myTable)
	fmt.Println("----------")
	fmt.Println(result)

	displayTableResultInTableView(result)
}

func createTable(table tableDbo, createSquenceTable ...bool) {
	//createSquenceTableVal := false
	//if len(createSquenceTable) > 0 {
	//	createSquenceTableVal = createSquenceTable[0]
	//}
	//
	//if table.Name == "sequences" && !createSquenceTableVal {
	//	fmt.Println("sequences table is reserved")
	//	return
	//}
	//
	// check for sequence table
	//if _, err := os.Stat(dbPath + "sequences" + tableDataFileEnding); os.IsNotExist(err) {
	//	createSequenceTable()
	//}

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

func addMyTableEntry(table tableDbo, id uint64, name string, birthday time.Time, isActive bool, salary float64) {
	tableDataFileName := dbPath + table.Name + tableDataFileEnding
	tableConfFileName := dbPath + table.Name + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		fmt.Println("Error reading file:")
		fmt.Println(err)
		return
	}

	var tableConf tableDbo

	err = json.Unmarshal(tableConfFile, &tableConf)

	fmt.Println(tableConf)

	dataFile, err := os.OpenFile(tableDataFileName, os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("Error opening file:")
		fmt.Println(err)
		return
	}

	metaByte := byte(0x01) // Example meta byte, for flags
	nameColumn, found := tableConf.GetColumnByName("name")
	if !found {
		fmt.Println("Column name not found")
	}
	nameByte := StringToFixedByteArray(name, nameColumn.DataLength)

	isActiveByte := byte(0x00)

	switch isActive {
	case true:
		isActiveByte = byte(0xFF)
	case false:
		isActiveByte = byte(0x01)
	}

	isActiveByteArray := []byte{isActiveByte}

	idByte := make([]byte, 8)

	binary.BigEndian.PutUint64(idByte, id)

	// Convert float64 → uint64 bits
	salaryBits := math.Float64bits(salary)

	// Create 8-byte slice
	salaryBytes := make([]byte, 8)

	// Choose byte order (LittleEndian or BigEndian)
	binary.LittleEndian.PutUint64(salaryBytes, salaryBits)

	birthdayBytes := make([]byte, 8)
	binary.LittleEndian.PutUint64(birthdayBytes, uint64(birthday.UnixNano()))

	content := ConcatBytes(
		idByte,
		nameByte,
		birthdayBytes,
		isActiveByteArray,
		salaryBytes,
	)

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

func readMyTableFull(table tableDbo) []map[string]any {
	tableDataFileName := dbPath + table.Name + tableDataFileEnding
	tableConfFileName := dbPath + table.Name + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		fmt.Println("Error reading file:")
		fmt.Println(err)
		return nil
	}

	var tableConf tableDbo

	err = json.Unmarshal(tableConfFile, &tableConf)

	fmt.Println(tableConf)

	dataFile, err := os.ReadFile(tableDataFileName)
	if err != nil {
		fmt.Println("Error opening file:")
		fmt.Println(err)
		return nil
	}

	fmt.Println(dataFile)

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
			log.Fatalln("Error reading entries: There are not enough bytes left in the file. The File is corrupt and can not be used by the Database. Fix it manually and never ever thouch those files again. ╚(•⌂•)╝")
			return nil
		}

		chunks = append(chunks, dataFile[i:end])
	}

	for _, chunk := range chunks {
		fmt.Println(string(chunk))
		fmt.Println("Metabyte " + string(chunk[0]))
		pointer := uint64(1)
		resultEntry := make(map[string]any)
		for _, col := range tableConf.Columns {
			fmt.Println("Name: " + col.Name + " Length: " + strconv.FormatUint(col.DataLength, 10))
			fmt.Println("Pointer: " + col.Name + " Length: " + strconv.FormatUint(col.DataLength, 10))
			a := chunk[pointer : col.DataLength+pointer]
			fmt.Println(string(a))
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
		fmt.Println("----------------------------")

	}

	fmt.Println(byteCountPerEntry)
	fmt.Println(len(dataFile) / byteCountPerEntry)
	fmt.Println("}}}}}}}}}}}}}}}}}}}")
	fmt.Println(len(chunks))

	return result
}

func displayTableResultInTableView(result []map[string]any) {
	// get all column names
	if len(result) == 0 {
		fmt.Println("No data to display")
		return
	}

	var columnNames []string
	for colName := range result[0] {
		columnNames = append(columnNames, colName)
	}
	// print column names
	for _, colName := range columnNames {
		fmt.Printf("%-20s", colName)
	}

	fmt.Println()

	// print rows
	for _, row := range result {
		for _, colName := range columnNames {
			formatted := formatTableValue(row[colName])
			fmt.Printf("%-20s", formatted)
		}
		fmt.Println()
	}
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

func TableToJSON(t tableDbo) (string, error) {
	jsonBytes, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func NewColumn(name string, datatype Datatypes, dataLength uint64, isNullable bool, isPk ...bool) column {
	isPKVal := false
	if len(isPk) > 0 {
		isPKVal = isPk[0]
	}
	return column{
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

func (t *tableDbo) GetColumnByName(name string) (*column, bool) {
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

//func createSequenceTable() {
//	sequenceTable := table{
//		Name: "sequences",
//		Columns: []column{
//			helperNewColumn("sequence_name", String, false),
//			helperNewColumn("sequence_value", Int, true),
//		},
//	}
//	createTable(sequenceTable, true)
//}
