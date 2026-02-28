package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"time"
)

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
