package main

import (
	"encoding/binary"
	"encoding/json"
	"math"
	"time"
)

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

func TableToJSON(t TableDbo) (string, error) {
	jsonBytes, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "", err
	}

	return string(jsonBytes), nil
}

func StringToFixedByteArray(s string, length uint64) []byte {
	result := make([]byte, length)
	copy(result, []byte(s))
	return result
}
