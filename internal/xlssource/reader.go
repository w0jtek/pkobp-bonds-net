package xlssource

import (
	"github.com/extrame/xls"
	"fmt"
	"strings"
	"strconv"
)

func ReadFile(filePath string) ([]Row, error) {
	xlFile, err := xls.Open(filePath, "utf-8")
	if err != nil {
		return nil, fmt.Errorf("failed to load file: %v", err)
	}

	sheet := xlFile.GetSheet(0)
	if sheet == nil {
		return nil, fmt.Errorf("failed to get sheet 0")
	}

	var rows []Row
	for i := 1; i <= int(sheet.MaxRow); i++ {
		row := sheet.Row(i)
		if row == nil {
			continue
		}

		issueCode := strings.TrimSpace(row.Col(0))
		if issueCode == "" {
			continue
		}

		quantityStr := strings.TrimSpace(row.Col(1))
		if quantityStr == "" {
			continue
		}

		quantity, err := strconv.Atoi(quantityStr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse quantity: %w", err)
		}

		currentValue, err := strconv.ParseFloat(row.Col(4), 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse current value: %w", err)
		}

		rows = append(rows, Row{
			LineNumber: i,
			IssueCode: issueCode,
			Quantity: quantity,
			CurrentValue: currentValue,
		})
	}
	return rows, nil
}

type Row struct {
	LineNumber int
	IssueCode string
	Quantity int
	CurrentValue float64
}
