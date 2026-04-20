package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func DisplayTableResultInTableView(tableName string, result []map[string]any) {
	if len(result) == 0 {
		fmt.Println("No data to display")
		return
	}

	var columnNames []string
	for colName := range result[0] {
		columnNames = append(columnNames, colName)
	}
	sort.Strings(columnNames)

	colWidths := make(map[string]int)

	for _, col := range columnNames {
		colWidths[col] = len(col)
	}

	for _, row := range result {
		for _, col := range columnNames {
			val := formatTableValue(row[col])
			if len(val) > colWidths[col] {
				colWidths[col] = len(val)
			}
		}
	}

	totalWidth := 1 // starting "+"
	for _, col := range columnNames {
		totalWidth += colWidths[col] + 3 // space + content + space + "|"
	}

	// First seperator with table name
	fmt.Print("+")

	title := " " + tableName + " "
	titleLen := len(title)

	if titleLen > totalWidth-1 {
		title = title[:totalWidth-1]
		titleLen = len(title)
	}

	fmt.Print(title)
	fmt.Print(strings.Repeat("-", totalWidth-1-titleLen))
	fmt.Println()

	printSeparator := func() {
		fmt.Print("+")
		for _, col := range columnNames {
			fmt.Print(strings.Repeat("-", colWidths[col]+2))
			fmt.Print("+")
		}
		fmt.Println()
	}

	// header
	fmt.Print("|")
	for _, col := range columnNames {
		fmt.Printf(" %-*s |", colWidths[col], col)
	}
	fmt.Println()

	printSeparator()

	// content
	for _, row := range result {
		fmt.Print("|")
		for _, col := range columnNames {
			val := formatTableValue(row[col])
			fmt.Printf(" %-*s |", colWidths[col], val)
		}
		fmt.Println()
	}

	printSeparator()
}

func formatTableValue(value any) string {
	if value == nil {
		return "NULL"
	}

	switch v := value.(type) {
	case *bool:
		if v == nil {
			return "NULL"
		}
		if *v {
			return "true"
		}
		return "false"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case *time.Time:
		if v == nil {
			return "NULL"
		}
		return formatTimeValue(*v)
	case time.Time:
		return formatTimeValue(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func formatTimeValue(v time.Time) string {
	if v.Hour() == 0 && v.Minute() == 0 && v.Second() == 0 {
		return v.Format(dateLayout)
	}

	if v.Nanosecond() == 0 {
		return v.Format(dateTimeLayout)
	}

	return v.Format(dateTimeNanoLayout)
}
