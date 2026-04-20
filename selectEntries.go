package main

import (
	"fmt"
	"reflect"
	"time"
)

func selectEntryPositions(table TableDbo, filters []FilterDbo, tableData []byte, byteCountPerEntry int64) []uint64 {
	type SelectEntriesTimings struct {
		OpenFile             time.Duration
		StatFile             time.Duration
		PrepareFilter        time.Duration
		ReadFilterValue      time.Duration
		ConvertFilterValue   time.Duration
		TypeCheck            time.Duration
		ValidateEntry        time.Duration
		DeduplicateAndAppend time.Duration
		Total                time.Duration
	}

	totalStart := time.Now()
	timings := SelectEntriesTimings{}

	var entryPos []uint64

	// Step 1: open file
	stepStart := time.Now()
	timings.OpenFile += time.Since(stepStart)
	// Step 2: stat file
	stepStart = time.Now()
	//fileStats, err := os.Stat(tableDataFileName)
	timings.StatFile += time.Since(stepStart)

	for _, filter := range filters {
		// Step 3: prepare filter metadata
		stepStart = time.Now()

		offsetForField := int64(1) // also meta byte
		sizeOfField := int64(0)
		countOffsetForField := true

		for _, col := range table.Columns {
			if countOffsetForField {
				if col.Name == filter.fieldName {
					countOffsetForField = false
					sizeOfField = int64(col.DataLength)
				} else {
					offsetForField += int64(col.DataLength)
				}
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
			filterValue := byteArrayToAny(*col, buffer)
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
				// Step 8: deduplicate + append
				stepStart = time.Now()
				if !existsUint64(entryPos, uint64(i)) {
					entryPos = append(entryPos, uint64(i))
				}
				timings.DeduplicateAndAppend += time.Since(stepStart)
			}
		}
	}

	timings.Total = time.Since(totalStart)

	fmt.Println("SelectEntries timings:")
	fmt.Println("  OpenFile:             ", timings.OpenFile)
	fmt.Println("  StatFile:             ", timings.StatFile)
	fmt.Println("  PrepareFilter:        ", timings.PrepareFilter)
	fmt.Println("  ReadFilterValue:      ", timings.ReadFilterValue)
	fmt.Println("  ConvertFilterValue:   ", timings.ConvertFilterValue)
	fmt.Println("  TypeCheck:            ", timings.TypeCheck)
	fmt.Println("  ValidateEntry:        ", timings.ValidateEntry)
	fmt.Println("  DeduplicateAndAppend: ", timings.DeduplicateAndAppend)
	fmt.Println("  Total:                ", timings.Total)

	return entryPos
}
