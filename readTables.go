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
	type SelectEntriesTimings struct {
		OpenFile             time.Duration
		StatFile             time.Duration
		PrepareFilter        time.Duration
		ReadFilterValue      time.Duration
		ConvertFilterValue   time.Duration
		TypeCheck            time.Duration
		ValidateEntry        time.Duration
		ReadWholeEntry       time.Duration
		ConvertWholeEntry    time.Duration
		DeduplicateAndAppend time.Duration
		Total                time.Duration
	}

	totalStart := time.Now()
	timings := SelectEntriesTimings{}

	var entries []map[string]any
	seenPKs := make(map[any]struct{})

	tableDataFileName := dbPath + table.Name + tableDataFileEnding

	// Step 1: open file
	stepStart := time.Now()
	file, err := os.Open(tableDataFileName)
	timings.OpenFile += time.Since(stepStart)
	if err != nil {
		panic(err)
	}
	tableData, err := os.ReadFile(tableDataFileName)
	if err != nil {
		panic(err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	// Step 2: stat file
	stepStart = time.Now()
	//fileStats, err := os.Stat(tableDataFileName)
	timings.StatFile += time.Since(stepStart)

	for _, filter := range filters {
		// Step 3: prepare filter metadata
		stepStart = time.Now()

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
			}
			if col.IsPK {
				primaryKeyField = col.Name
			}
		}

		col, _ := findColumnByName(table.Columns, filter.fieldName)

		timings.PrepareFilter += time.Since(stepStart)

		for i := int64(0); i < int64(len(tableData)); i += byteCountPerEntry {
			// Step 4: read filter field bytes
			stepStart = time.Now()
			buffer := make([]byte, sizeOfField)
			//_, err = file.ReadAt(buffer, i+offsetForField)
			buffer = tableData[i+offsetForField : i+offsetForField+sizeOfField]
			timings.ReadFilterValue += time.Since(stepStart)

			// Step 5: convert filter field bytes
			stepStart = time.Now()
			filterValue := ByteArrayToAny(*col, buffer)
			timings.ConvertFilterValue += time.Since(stepStart)

			// Step 6: type check
			stepStart = time.Now()
			if reflect.TypeOf(filterValue) != reflect.TypeOf(filter.filterValue) {
				fmt.Println(
					"Type mismatch; type from DB: ",
					reflect.TypeOf(filterValue),
					" type from filter: ",
					reflect.TypeOf(filter.filterValue),
					"",
				)
				timings.TypeCheck += time.Since(stepStart)
				break
			}
			timings.TypeCheck += time.Since(stepStart)

			// Step 7: validate entry
			stepStart = time.Now()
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
			timings.ValidateEntry += time.Since(stepStart)

			if isValidEntry {
				// Step 8: read whole entry
				stepStart = time.Now()
				holeEntry := make([]byte, byteCountPerEntry)
				//_, err = file.ReadAt(holeEntry, i)
				holeEntry = tableData[i : i+byteCountPerEntry]
				timings.ReadWholeEntry += time.Since(stepStart)

				// Step 9: convert whole entry
				stepStart = time.Now()
				pointer := uint64(1)
				resultEntry := make(map[string]any)
				for _, col := range table.Columns {
					a := holeEntry[pointer : uint64(col.DataLength)+pointer]
					pointer += uint64(col.DataLength)

					aVal := ByteArrayToAny(col, a)
					resultEntry[col.Name] = aVal
				}
				timings.ConvertWholeEntry += time.Since(stepStart)

				// Step 10: deduplicate + append
				stepStart = time.Now()
				pk := resultEntry[primaryKeyField]
				if _, exists := seenPKs[pk]; !exists {
					seenPKs[pk] = struct{}{}
					entries = append(entries, resultEntry)
				}
				timings.DeduplicateAndAppend += time.Since(stepStart)
			}
		}
	}

	timings.Total = time.Since(totalStart)

	fmt.Println("selectEntries timings:")
	fmt.Println("  OpenFile:             ", timings.OpenFile)
	fmt.Println("  StatFile:             ", timings.StatFile)
	fmt.Println("  PrepareFilter:        ", timings.PrepareFilter)
	fmt.Println("  ReadFilterValue:      ", timings.ReadFilterValue)
	fmt.Println("  ConvertFilterValue:   ", timings.ConvertFilterValue)
	fmt.Println("  TypeCheck:            ", timings.TypeCheck)
	fmt.Println("  ValidateEntry:        ", timings.ValidateEntry)
	fmt.Println("  ReadWholeEntry:       ", timings.ReadWholeEntry)
	fmt.Println("  ConvertWholeEntry:    ", timings.ConvertWholeEntry)
	fmt.Println("  DeduplicateAndAppend: ", timings.DeduplicateAndAppend)
	fmt.Println("  Total:                ", timings.Total)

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
