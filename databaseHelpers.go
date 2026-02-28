package main

func NewColumn(name string, datatype Datatypes, dataLength uint64, isNullable bool, isPk ...bool) Column {
	isPKVal := false
	if len(isPk) > 0 {
		isPKVal = isPk[0]
	}
	return Column{
		Name:       name,
		Datatype:   datatype,
		IsPK:       isPKVal,
		IsNullable: isNullable,
		DataLength: dataLength,
	}
}
func (t *TableDbo) GetColumnByName(name string) (*Column, bool) {
	for i := range t.Columns {
		if t.Columns[i].Name == name {
			return &t.Columns[i], true
		}
	}
	return nil, false
}
