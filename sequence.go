package main

import "fmt"

func createSequenceTable() {
	sequenceTable := TableDbo{
		Name: "sequences",
		Columns: []Column{
			NewColumn(0, "sequence_name", String, 255, false, true),
			NewColumn(1, "sequence_value", UInt, 8, false),
			NewColumn(2, "sequence_steps", UInt, 8, false),
		},
	}
	createTable(sequenceTable, true)
}

func createNewSequence(sequenceName string, startValue uint64, steps uint64) error {
	sequenceTable, err := getTable("sequences")
	if err != nil {
		return fmt.Errorf("could not get sequence table: %s", err)
	}

	addTableEntry(*sequenceTable, map[string]any{
		"sequence_name":  sequenceName,
		"sequence_value": startValue,
		"sequence_steps": steps,
	})
	return nil
}

func getSequence(sequenceName string) (*uint64, error) {
	// TODO I need to make entries editable :-(
	fmt.Println("getSequence for sequenceName: " + sequenceName)
	return nil, fmt.Errorf("not implemented yet")
}
