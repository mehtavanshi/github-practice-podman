package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

func main() {
	csvPath := "/data/products.csv"

	fmt.Println("Processing products from", csvPath)

	file, err := os.Open(csvPath)
	if err != nil {
		fmt.Println("ERROR: Unable to open CSV file:", err)
		os.Exit(1)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // allow malformed rows

	// Read header
	header, err := reader.Read()
	if err == io.EOF {
		fmt.Println("CSV file is empty")
		return
	}
	if err != nil {
		fmt.Println("ERROR: Unable to read CSV header:", err)
		return
	}

	// Find category_id column index
	categoryIdx := -1
	for i, col := range header {
		if col == "category_id" {
			categoryIdx = i
			break
		}
	}

	if categoryIdx == -1 {
		fmt.Println("ERROR: category_id column not found")
		return
	}

	total := 0
	malformed := 0
	categoryCount := make(map[string]int)

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			malformed++
			continue
		}

		if categoryIdx >= len(record) {
			malformed++
			continue
		}

		category := record[categoryIdx]
		if category == "" {
			malformed++
			continue
		}

		total++
		categoryCount[category]++
	}

	fmt.Println("Total products:", total)
	fmt.Println("Category breakdown:")
	for cat, count := range categoryCount {
		fmt.Printf("  %s: %d\n", cat, count)
	}
	fmt.Println("Malformed rows skipped:", malformed)
}
