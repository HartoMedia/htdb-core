package main

import (
	"fmt"
	"os"
)

func deleteEntries(table TableDbo, filters []FilterDbo) []map[string]any {
	var entries []map[string]any
	tableDataFileName := dbPath + table.Name + tableDataFileEnding

	file, err := os.Open(tableDataFileName)
	if err != nil {
		fmt.Println("Error opening file:")
		fmt.Println(err)
		return nil
	}

	tableData, err := os.ReadFile(tableDataFileName)
	if err != nil {
		fmt.Println("Error reading file:")
		fmt.Println(err)
		return nil
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	byteCountPerEntry := uint64(1) // meta byte
	for _, col := range table.Columns {
		byteCountPerEntry += uint64(col.DataLength)
	}

	entryPos := selectEntryPositions(table, filters, tableData, int64(byteCountPerEntry))
	fmt.Println("entryPos:", entryPos)

	sortDesc(entryPos)

	for _, position := range entryPos {
		holeEntry := make([]byte, byteCountPerEntry)
		copy(holeEntry, tableData[position:position+byteCountPerEntry])

		tableData = append(tableData[:position], tableData[position+byteCountPerEntry:]...)

		// Convert that sucker
		pointer := uint64(1) // 1 because Harto thought he would need a meta byte but never used it
		resultEntry := make(map[string]any)
		for _, col := range table.Columns {
			a := holeEntry[pointer : uint64(col.DataLength)+pointer]
			pointer += uint64(col.DataLength)

			aVal := ByteArrayToAny(col, a)
			resultEntry[col.Name] = aVal
		}
		entries = append(entries, resultEntry)
	}

	if len(entries) == 0 {
		fmt.Println("No entries found for deletion")
		return nil
	}
	err = os.WriteFile(tableDataFileName, tableData, 0644)
	if err != nil {
		fmt.Println("Error writing file:")
		fmt.Println(err)
		return nil
	}
	return entries
}
