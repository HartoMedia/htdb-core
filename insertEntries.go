package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func InsertEntry(table TableDbo, data map[string]any) {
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
		log.Fatalln("Column count (" + string(rune(columnCount)) + ") does not match data count (" + string(rune(dataCount)) + ")")
	}

	var content []byte

	//for _, entry := range data {
	for _, columname := range tableConf.Columns {
		entryResult := anyToByteArray(data[columname.Name], int(columname.DataLength))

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

func InsertEntries(table TableDbo, data []map[string]any) {
	for _, entry := range data {
		InsertEntry(table, entry)
	}
}
