package main

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"time"
)

type FilterTypes string

const (
	equals     FilterTypes = "="
	notEquals  FilterTypes = "!="
	gt         FilterTypes = ">"
	gte        FilterTypes = ">="
	lt         FilterTypes = "<"
	lte        FilterTypes = "<="
	startsWith FilterTypes = "begins with"
	endsWith   FilterTypes = "ends with"
	like       FilterTypes = "like"
)

type FilterDbo struct {
	fieldName   string
	filterType  FilterTypes
	filterValue any
}

func selectTableFull(table TableDbo) []map[string]any {
	tableDataFileName := dbPath + table.Name + tableDataFileEnding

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
	for _, col := range table.Columns {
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
		for _, col := range table.Columns {
			a := chunk[pointer : col.DataLength+pointer]
			pointer += col.DataLength

			var aVal any

			aVal = ByteArrayToAny(col, a)

			resultEntry[col.Name] = aVal
		}

		result = append(result, resultEntry)

	}
	return result
}

func selectEntries(table TableDbo, filters []FilterDbo) []map[string]any {
	var entries []map[string]any
	seenPKs := make(map[any]struct{})

	tableDataFileName := dbPath + table.Name + tableDataFileEnding

	file, err := os.Open(tableDataFileName)
	if err != nil {
		panic(err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	fileStats, err := os.Stat(tableDataFileName)
	if err != nil {
		panic(err)
	}

	for _, filter := range filters {
		byteCountPerEntry := int64(1) // meta byte
		offsetForField := int64(1)    // also meta byte
		sizeOfField := int64(0)
		countOffsetForField := true
		var primaryKeyField string

		for _, col := range table.Columns {
			byteCountPerEntry += int64(col.DataLength)
			if countOffsetForField {
				if col.Name == filter.fieldName {
					countOffsetForField = false
					sizeOfField = int64(col.DataLength)
				} else {
					offsetForField += int64(col.DataLength)
				}
				if col.IsPK {
					primaryKeyField = col.Name
				}
			}
		}

		for i := int64(0); i < fileStats.Size(); i += byteCountPerEntry {
			buffer := make([]byte, sizeOfField)
			_, err = file.ReadAt(buffer, i+offsetForField)
			if err != nil {
				panic(err)
			}

			col, _ := findColumnByName(table.Columns, filter.fieldName)

			filterValue := ByteArrayToAny(*col, buffer)

			if reflect.TypeOf(filterValue) != reflect.TypeOf(filter.filterValue) {
				fmt.Println("Type mismatch; type from DB: ", reflect.TypeOf(filterValue), " type from filter: ", reflect.TypeOf(filter.filterValue), "")
				break
			}

			var isValidEntry bool

			switch reflect.TypeOf(filterValue) {
			case reflect.TypeOf(float64(0)):
				isValidEntry = filterMethodNumerics(filterValue, filter)
			case reflect.TypeOf(int64(0)):
				isValidEntry = filterMethodNumerics(filterValue, filter)
			case reflect.TypeOf(uint64(0)):
				isValidEntry = filterMethodNumerics(filterValue, filter)
			case reflect.TypeOf(time.Now()):
				isValidEntry = filterMethodNumerics(filterValue, filter)
			case reflect.TypeOf("TODO: add easter egg here"):
				isValidEntry = filterMethodString(filterValue, filter)
			default:
				fmt.Println("Not a valid Datatype from Database")
			}

			if isValidEntry {
				holeEntry := make([]byte, byteCountPerEntry)
				_, err = file.ReadAt(holeEntry, i)
				if err != nil {
					panic(err)
				}

				pointer := uint64(1)
				resultEntry := make(map[string]any)
				for _, col := range table.Columns {
					a := holeEntry[pointer : col.DataLength+pointer]
					pointer += col.DataLength

					var aVal any

					aVal = ByteArrayToAny(col, a)

					resultEntry[col.Name] = aVal
				}

				pk := resultEntry[primaryKeyField]
				if _, exists := seenPKs[pk]; !exists {
					seenPKs[pk] = struct{}{}
					entries = append(entries, resultEntry)
				}
			}
		}
	}
	return entries
}

func filterMethodString(filterValue any, filter FilterDbo) bool {
	comparableValue, err := toComparableStringValue(filterValue)
	if !err {
		fmt.Println("Error converting value to comparable value")
	}
	comparableFilter, err := toComparableStringValue(filter.filterValue)
	if !err {
		fmt.Println("Error converting value to comparable value")
	}
	switch filter.filterType {
	case equals:
		return comparableValue == comparableFilter
	case notEquals:
		return comparableValue != comparableFilter
	case startsWith:
		return strings.HasPrefix(comparableValue, comparableFilter)
	case endsWith:
		return strings.HasSuffix(comparableValue, comparableFilter)
	case like:
		return strings.Contains(comparableValue, comparableFilter)
	default:
		fmt.Println("Not a valid filter type for numeric values")
	}

	return false
}

func filterMethodNumerics(filterValue any, filter FilterDbo) bool {
	comparableValue, err := toComparableFloatValue(filterValue)
	if !err {
		fmt.Println("Error converting value to comparable value")
	}
	comparableFilter, err := toComparableFloatValue(filter.filterValue)
	if !err {
		fmt.Println("Error converting value to comparable value")
	}
	switch filter.filterType {
	case equals:
		return comparableValue == comparableFilter
	case notEquals:
		return comparableValue != comparableFilter
	case gt:
		return comparableValue > comparableFilter
	case gte:
		return comparableValue >= comparableFilter
	case lt:
		return comparableValue < comparableFilter
	case lte:
		return comparableValue <= comparableFilter
	default:
		fmt.Println("Not a valid filter type for numeric values")
	}
	return false
}
