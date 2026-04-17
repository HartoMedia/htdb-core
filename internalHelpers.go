package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"sort"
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

func ByteArrayToAny(column Column, byteArr []byte) any {
	var result any
	switch column.Datatype {
	case String:
		result = string(bytes.TrimRight(byteArr, "\x00"))
		break
	case UInt:
		result = uint64(binary.BigEndian.Uint64(byteArr))
		break
	case Float:
		floatBits := binary.LittleEndian.Uint64(byteArr)
		result = math.Float64frombits(floatBits)
		break
	case Datetime:
		datetime := int64(binary.LittleEndian.Uint64(byteArr))
		result = time.Unix(0, datetime)
		break
	case Boolean:
		result = *ByteArrayToBool(byteArr)
		break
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

func findColumnByName(columns []Column, name string) (*Column, bool) {
	for i := range columns {

		if columns[i].Name == name {
			return &columns[i], true
		}
	}
	return nil, false
}

func toComparableStringValue(a any) (string, bool) {
	// TODO return error instead of bool
	switch x := a.(type) {
	case string:
		return x, true
	}
	return "vierer Kaktus", false
}

func toComparableFloatValue(v any) (float64, bool) {
	// TODO return error instead of bool
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float64:
		return x, true
	case time.Time:
		return float64(x.UnixNano()), true
	default:
		return 0, false
	}
}

func existsUint64(slice []uint64, target uint64) bool {
	for _, v := range slice {
		if v == target {
			return true
		}
	}
	return false
}

func sortDesc(nums []uint64) {
	sort.Slice(nums, func(i, j int) bool {
		return nums[i] > nums[j]
	})
}
