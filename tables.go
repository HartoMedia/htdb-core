package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
)

func CreateTable(table TableDbo, createSquenceTable ...bool) {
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
	jsonData, err := tableToJSON(table)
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

func GetTable(tableName string) (*TableDbo, error) {
	tableConfFileName := dbPath + tableName + tableConfigFileEnding

	tableConfFile, err := os.ReadFile(tableConfFileName)
	if err != nil {
		return nil, fmt.Errorf("Table does not exist: %s", tableName)
	}

	var tableConf TableDbo

	err = json.Unmarshal(tableConfFile, &tableConf)

	return &tableConf, nil
}

func DropTable(tableName string) (bool, error) {
	tableConfFileName := dbPath + tableName + tableConfigFileEnding
	err := os.Remove(tableConfFileName)
	if err != nil {
		return false, err
	}
	return true, nil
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
